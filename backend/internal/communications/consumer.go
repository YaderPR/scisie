package communications

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"scisie/backend/internal/platform/natsbus"
)

const (
	alertConsumerDurable = "communication-service-alertas"
	alertFilterSubject   = "core.alerta.>"
)

// AlertProcessor procesa eventos de alerta de forma idempotente.
type AlertProcessor interface {
	ProcessAlertEvent(ctx context.Context, event AlertEvent) (AlertProcessResult, error)
}

// AlertConsumer mantiene un consumidor durable de JetStream sobre
// core.alerta.> y reconecta si NATS se cae. Si el servicio arranca antes de
// que exista el stream, lo crea; los eventos no confirmados permanecen en el
// stream para el siguiente intento (RNF-21).
type AlertConsumer struct {
	nats      natsbus.Config
	processor AlertProcessor
	logger    *slog.Logger
	retryWait time.Duration
}

// NewAlertConsumer construye el consumidor durable.
func NewAlertConsumer(cfg natsbus.Config, processor AlertProcessor, logger *slog.Logger) *AlertConsumer {
	if logger == nil {
		logger = slog.Default()
	}
	return &AlertConsumer{
		nats:      cfg,
		processor: processor,
		logger:    logger,
		retryWait: 5 * time.Second,
	}
}

// Run se ejecuta en segundo plano hasta que se cancela el contexto.
func (c *AlertConsumer) Run(ctx context.Context) {
	if c == nil || c.processor == nil {
		return
	}
	for {
		if ctx.Err() != nil {
			return
		}
		if err := c.consume(ctx); err != nil && ctx.Err() == nil {
			c.logger.Warn("consumidor de alertas sin conexión con NATS; reintentando", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(c.retryWait):
		}
	}
}

func (c *AlertConsumer) consume(parent context.Context) error {
	conn, err := natsbus.Connect(c.nats, "scisie-communication-service")
	if err != nil {
		return err
	}
	defer conn.Close()

	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	conn.SetClosedHandler(func(_ *nats.Conn) { cancel() })

	js, err := jetstream.New(conn)
	if err != nil {
		return err
	}
	if err := natsbus.EnsureStream(ctx, js); err != nil {
		return err
	}
	stream, err := js.Stream(ctx, natsbus.StreamName)
	if err != nil {
		return err
	}
	consumer, err := stream.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
		Durable:       alertConsumerDurable,
		Description:   "Consumidor durable de alertas de inventario para communication-service",
		FilterSubject: alertFilterSubject,
		AckPolicy:     jetstream.AckExplicitPolicy,
		AckWait:       30 * time.Second,
		MaxDeliver:    8,
		// El reintento se controla explícitamente con NakWithDelay(5s) tras un
		// fallo transitorio; no se configura BackOff del servidor para no
		// alargar en exceso la espera entre intentos.
		DeliverPolicy: jetstream.DeliverAllPolicy,
		ReplayPolicy:  jetstream.ReplayInstantPolicy,
	})
	if err != nil {
		return err
	}

	consumeCtx, err := consumer.Consume(func(msg jetstream.Msg) {
		c.handleMessage(ctx, msg)
	})
	if err != nil {
		return err
	}
	<-ctx.Done()
	consumeCtx.Stop()
	return nil
}

// handleMessage valida el evento, lo procesa y decide el ack. Un payload
// inválido se termina (no se arregla reintentando); un fallo transitorio,
// como authz-service no disponible, se niega con retardo para reintentar.
func (c *AlertConsumer) handleMessage(ctx context.Context, msg jetstream.Msg) {
	event, err := ParseAlertEvent(msg.Subject(), msg.Data())
	if err != nil {
		c.logger.Warn("evento de alerta inválido; se descarta", "subject", msg.Subject(), "error", err)
		_ = msg.Term()
		return
	}
	result, err := c.processor.ProcessAlertEvent(ctx, event)
	if err != nil {
		c.logger.Warn("no se pudo procesar alerta; se reintentará",
			"event_id", event.EventID, "subject", event.Subject, "error", err)
		if errors.Is(ctx.Err(), context.Canceled) {
			return
		}
		_ = msg.NakWithDelay(5 * time.Second)
		return
	}
	if err := msg.Ack(); err != nil {
		c.logger.Warn("no se pudo confirmar evento de alerta en NATS", "event_id", event.EventID, "error", err)
		return
	}
	if result.Duplicado {
		c.logger.Info("evento de alerta duplicado ignorado", "event_id", event.EventID)
		return
	}
	c.logger.Info("alerta procesada",
		"event_id", event.EventID,
		"subject", event.Subject,
		"notificaciones", result.Notificaciones,
		"correos", result.Correos,
	)
}
