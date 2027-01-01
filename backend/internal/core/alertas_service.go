package core

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// AlertService implementa la configuración de reglas y la evaluación de
// alertas automáticas (RF-43, CU-19 y CU-21).
type AlertManager struct {
	repo   alertRepository
	logger *slog.Logger
}

// NewAlertService construye el servicio de alertas sobre PostgreSQL.
func NewAlertService(pool *pgxpool.Pool, logger *slog.Logger) *AlertManager {
	if logger == nil {
		logger = slog.Default()
	}
	return &AlertManager{repo: newRepository(pool), logger: logger}
}

func newAlertServiceWithRepository(repo alertRepository, logger *slog.Logger) *AlertManager {
	if logger == nil {
		logger = slog.Default()
	}
	return &AlertManager{repo: repo, logger: logger}
}

func (s *AlertManager) ListReglas(ctx context.Context) ([]ReglaAlerta, error) {
	rules, err := s.repo.listReglas(ctx)
	if err != nil {
		return nil, err
	}
	if rules == nil {
		rules = []ReglaAlerta{}
	}
	return rules, nil
}

func (s *AlertManager) UpdateRegla(ctx context.Context, clave string, input ReglaAlertaInput, actorSub string) (*ReglaAlerta, error) {
	clave = strings.TrimSpace(clave)
	if _, ok := alertRuleMeta[clave]; !ok {
		return nil, ErrReglaNotFound
	}
	if input.Activa == nil {
		return nil, invalid("El campo «activa» es obligatorio")
	}
	if input.DiasUmbral <= 0 {
		return nil, invalid("El umbral en días debe ser mayor que cero")
	}
	if input.DiasUmbral > 3650 {
		return nil, invalid("El umbral en días no puede superar 3650 días")
	}
	actorSub = strings.TrimSpace(actorSub)
	if actorSub == "" {
		return nil, invalid("No se pudo identificar al usuario que actualiza la regla")
	}
	return s.repo.updateRegla(ctx, clave, *input.Activa, input.DiasUmbral, actorSub)
}

func (s *AlertManager) Evaluate(ctx context.Context, now time.Time) (int, error) {
	if now.IsZero() {
		now = time.Now()
	}
	return s.repo.evaluateActiveRules(ctx, now.UTC())
}

// AlertScheduler ejecuta la evaluación de alertas al arrancar y después cada
// intervalo. Un error se registra y se reintenta en el siguiente ciclo; nunca
// detiene core-api.
type AlertScheduler struct {
	service  AlertService
	interval time.Duration
	logger   *slog.Logger
}

// NewAlertScheduler construye el planificador periódico de alertas.
func NewAlertScheduler(service AlertService, interval time.Duration, logger *slog.Logger) *AlertScheduler {
	if logger == nil {
		logger = slog.Default()
	}
	return &AlertScheduler{service: service, interval: interval, logger: logger}
}

// Run bloquea hasta que se cancela el contexto.
func (s *AlertScheduler) Run(ctx context.Context) {
	if s == nil || s.service == nil || s.interval <= 0 {
		return
	}
	s.evaluate(ctx)
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.evaluate(ctx)
		}
	}
}

func (s *AlertScheduler) evaluate(ctx context.Context) {
	count, err := s.service.Evaluate(ctx, time.Now())
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			s.logger.Error("no se pudieron evaluar las reglas de alerta", "error", err)
		}
		return
	}
	if count > 0 {
		s.logger.Info("alertas automáticas generadas", "cantidad", count)
	}
}
