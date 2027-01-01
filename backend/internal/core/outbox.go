package core

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"scisie/backend/internal/platform/natsbus"
	"scisie/backend/internal/platform/uuid"
)

// Publisher abstrae la publicación de eventos para probar el relay sin NATS.
type Publisher interface {
	Publish(ctx context.Context, subject, eventID string, payload []byte) error
}

// OutboxRelay publica en NATS los eventos pendientes de core.outbox_eventos y
// marca los publicados. Si NATS no está disponible, el evento permanece en
// PostgreSQL con reintento (RNF-21, RNF-22).
type OutboxRelay struct {
	repo      outboxRepository
	publisher Publisher
	logger    *slog.Logger
	interval  time.Duration
	batchSize int
}

// NewOutboxRelay construye el relay del outbox.
func NewOutboxRelay(pool *pgxpool.Pool, publisher Publisher, interval time.Duration, logger *slog.Logger) *OutboxRelay {
	if logger == nil {
		logger = slog.Default()
	}
	return &OutboxRelay{
		repo:      newOutboxStore(pool),
		publisher: publisher,
		logger:    logger,
		interval:  interval,
		batchSize: 50,
	}
}

func newOutboxRelayWithRepository(repo outboxRepository, publisher Publisher, logger *slog.Logger) *OutboxRelay {
	if logger == nil {
		logger = slog.Default()
	}
	return &OutboxRelay{repo: repo, publisher: publisher, logger: logger, batchSize: 50}
}

// Run publica al arrancar y después cada intervalo hasta cancelar el contexto.
func (r *OutboxRelay) Run(ctx context.Context) {
	if r == nil || r.repo == nil || r.publisher == nil || r.interval <= 0 {
		return
	}
	r.publish(ctx)
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.publish(ctx)
		}
	}
}

func (r *OutboxRelay) publish(ctx context.Context) {
	count, err := r.PublishPending(ctx)
	if err != nil && !errors.Is(err, context.Canceled) {
		r.logger.Warn("relay de outbox con eventos pendientes", "error", err)
	}
	if count > 0 {
		r.logger.Info("eventos de dominio publicados en NATS", "cantidad", count)
	}
}

// PublishPending publica un lote de eventos pendientes. Ante el primer fallo
// deja el evento con backoff y devuelve el error para el siguiente ciclo.
func (r *OutboxRelay) PublishPending(ctx context.Context) (int, error) {
	if r == nil || r.repo == nil || r.publisher == nil {
		return 0, errors.New("relay de outbox sin configuración")
	}
	events, err := r.repo.pendingOutbox(ctx, r.batchSize)
	if err != nil {
		return 0, err
	}
	published := 0
	for _, event := range events {
		if err := r.publisher.Publish(ctx, event.Tipo, event.EventID, event.Payload); err != nil {
			next := time.Now().Add(outboxBackoff(event.Intentos + 1))
			if markErr := r.repo.markOutboxFailed(ctx, event.ID, err.Error(), next); markErr != nil {
				return published, fmt.Errorf("no se pudo marcar el evento fallido: %w", markErr)
			}
			return published, err
		}
		if err := r.repo.markOutboxPublished(ctx, event.ID); err != nil {
			return published, err
		}
		published++
	}
	return published, nil
}

func outboxBackoff(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	shift := attempt
	if shift > 7 {
		shift = 7
	}
	return time.Duration(1<<shift) * time.Second
}

// NATSPublisher mantiene una conexión perezosa a NATS JetStream y publica
// eventos en el stream compartido. Si la conexión cae, se reconecta en el
// siguiente intento.
type NATSPublisher struct {
	cfg  natsbus.Config
	name string

	mu   sync.Mutex
	conn *nats.Conn
	js   jetstream.JetStream
}

// NewNATSPublisher construye el publicador sin abrir conexión todavía.
func NewNATSPublisher(cfg natsbus.Config, name string) *NATSPublisher {
	if name == "" {
		name = "scisie-core-api"
	}
	return &NATSPublisher{cfg: cfg, name: name}
}

func (p *NATSPublisher) ensure(ctx context.Context) (jetstream.JetStream, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.js != nil && p.conn != nil && !p.conn.IsClosed() {
		return p.js, nil
	}
	conn, err := natsbus.Connect(p.cfg, p.name)
	if err != nil {
		return nil, err
	}
	js, err := jetstream.New(conn)
	if err != nil {
		conn.Close()
		return nil, err
	}
	if err := natsbus.EnsureStream(ctx, js); err != nil {
		conn.Close()
		return nil, err
	}
	p.conn = conn
	p.js = js
	return js, nil
}

// Publish envía el evento con Nats-Msg-Id para la deduplicación del stream.
func (p *NATSPublisher) Publish(ctx context.Context, subject, eventID string, payload []byte) error {
	if p == nil {
		return errors.New("publicador NATS nulo")
	}
	if subject == "" {
		return errors.New("evento sin asunto NATS")
	}
	if eventID == "" {
		eventID = uuid.New()
	}
	js, err := p.ensure(ctx)
	if err != nil {
		return fmt.Errorf("NATS no disponible: %w", err)
	}
	_, err = js.PublishMsg(ctx, &nats.Msg{
		Subject: subject,
		Data:    payload,
		Header:  nats.Header{"Nats-Msg-Id": []string{eventID}},
	})
	if err != nil {
		// Se descarta la conexión para reintentar con una nueva en el próximo ciclo.
		p.mu.Lock()
		if p.conn != nil {
			p.conn.Close()
		}
		p.conn = nil
		p.js = nil
		p.mu.Unlock()
		return fmt.Errorf("no se pudo publicar en NATS: %w", err)
	}
	return nil
}
