package communications

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// emailQueue es la parte del repositorio que usa el worker SMTP.
type EmailQueue interface {
	pendingEmails(ctx context.Context, limit int) ([]EntregaCorreo, error)
	markEmailSent(ctx context.Context, id string) error
	markEmailFailed(ctx context.Context, id, message string, next time.Time, final bool) error
}

// EmailWorker procesa communications.entregas_correo en segundo plano. Los
// fallos SMTP no llegan al usuario: se reintentan con backoff y, tras
// max_intentos, la entrega queda como fallida con el último error (RNF-22).
type EmailWorker struct {
	queue     EmailQueue
	mailer    Mailer
	interval  time.Duration
	batchSize int
	logger    *slog.Logger
	now       func() time.Time
}

// NewEmailWorker construye el worker SMTP.
func NewEmailWorker(queue EmailQueue, mailer Mailer, interval time.Duration, logger *slog.Logger) *EmailWorker {
	if logger == nil {
		logger = slog.Default()
	}
	if interval <= 0 {
		interval = 5 * time.Second
	}
	return &EmailWorker{
		queue:     queue,
		mailer:    mailer,
		interval:  interval,
		batchSize: 20,
		logger:    logger,
		now:       time.Now,
	}
}

// Run procesa la cola al arrancar y después en cada intervalo hasta cancelar
// el contexto.
func (w *EmailWorker) Run(ctx context.Context) {
	if w == nil || w.queue == nil || w.mailer == nil {
		return
	}
	w.process(ctx)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.process(ctx)
		}
	}
}

func (w *EmailWorker) process(ctx context.Context) {
	sent, failed, retried, err := w.ProcessPending(ctx)
	if err != nil && !errors.Is(err, context.Canceled) {
		w.logger.Warn("worker SMTP con error al consultar la cola", "error", err)
	}
	if sent > 0 || failed > 0 || retried > 0 {
		w.logger.Info("worker SMTP procesó entregas", "enviadas", sent, "reintento", retried, "fallidas", failed)
	}
}

// ProcessPending envía un lote de correos pendientes. Devuelve cuántos se
// enviaron, cuántos quedaron fallidos definitivamente y cuántos se
// reintentarán más tarde.
func (w *EmailWorker) ProcessPending(ctx context.Context) (sent, failed, retried int, err error) {
	if w == nil || w.queue == nil || w.mailer == nil {
		return 0, 0, 0, errors.New("worker SMTP sin configuración")
	}
	items, err := w.queue.pendingEmails(ctx, w.batchSize)
	if err != nil {
		return 0, 0, 0, err
	}
	for _, item := range items {
		if ctx.Err() != nil {
			return sent, failed, retried, ctx.Err()
		}
		sendErr := w.mailer.Send(ctx, item.DestinatarioEmail, item.Asunto, item.CuerpoHTML, item.CuerpoTexto)
		if sendErr == nil {
			if err := w.queue.markEmailSent(ctx, item.ID); err != nil {
				return sent, failed, retried, err
			}
			sent++
			continue
		}
		attempt := item.Intentos + 1
		maxAttempts := item.MaxIntentos
		if maxAttempts <= 0 {
			maxAttempts = 5
		}
		final := attempt >= maxAttempts
		next := w.now().Add(emailBackoff(attempt))
		if err := w.queue.markEmailFailed(ctx, item.ID, sendErr.Error(), next, final); err != nil {
			return sent, failed, retried, err
		}
		if final {
			failed++
			w.logger.Warn("entrega de correo fallida definitivamente",
				"entrega_id", item.ID, "intentos", attempt, "error", sendErr.Error())
		} else {
			retried++
			w.logger.Warn("entrega de correo falló; se reintentará",
				"entrega_id", item.ID, "intentos", attempt, "error", sendErr.Error())
		}
	}
	return sent, failed, retried, nil
}

// emailBackoff crece de forma exponencial desde 30 segundos hasta 1 hora.
func emailBackoff(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	shift := attempt - 1
	if shift > 7 {
		shift = 7
	}
	delay := 30 * time.Second * time.Duration(1<<shift)
	if delay > time.Hour {
		return time.Hour
	}
	return delay
}
