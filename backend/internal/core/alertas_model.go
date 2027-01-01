package core

import (
	"context"
	"errors"
	"time"
)

// Errores de negocio del módulo de alertas.
var (
	ErrReglaNotFound = errors.New("regla de alerta no encontrada")
	ErrOutboxEmpty   = errors.New("no hay eventos pendientes")
)

// ReglaAlerta representa una regla configurable de alertas automáticas
// (RF-43). El nombre y la descripción son metadatos de presentación.
type ReglaAlerta struct {
	Clave          string    `json:"clave"`
	Nombre         string    `json:"nombre"`
	Descripcion    string    `json:"descripcion"`
	Activa         bool      `json:"activa"`
	DiasUmbral     int       `json:"dias_umbral"`
	ActualizadoPor string    `json:"actualizado_por_sub,omitempty"`
	ActualizadoEn  time.Time `json:"actualizado_en"`
}

// ReglaAlertaInput contiene la configuración editable de una regla.
type ReglaAlertaInput struct {
	Activa     *bool `json:"activa"`
	DiasUmbral int   `json:"dias_umbral"`
}

// AlertaGenerada es el resultado de una evaluación (se usa en pruebas y
// respuestas de diagnóstico interno).
type AlertaGenerada struct {
	ID         string
	ReglaClave string
	EquipoID   string
	Fecha      string
	EventID    string
}

// EventoOutbox es un evento pendiente de publicar en NATS.
type EventoOutbox struct {
	ID       int64
	EventID  string
	Tipo     string
	Payload  []byte
	Intentos int
}

// alertRuleMeta describe las tres reglas del sistema para la UI y la
// documentación. Las claves deben coincidir con el CHECK de core.reglas_alerta.
var alertRuleMeta = map[string]struct {
	Nombre      string
	Descripcion string
}{
	"garantia_por_vencer": {
		Nombre:      "Garantía próxima a vencer",
		Descripcion: "Avisa cuando la fecha de fin de garantía de un equipo está dentro del umbral de días configurado.",
	},
	"sin_movimiento": {
		Nombre:      "Equipo sin movimientos",
		Descripcion: "Avisa cuando un equipo lleva más días sin movimientos que el umbral configurado (o desde su registro si nunca tuvo movimientos).",
	},
	"mantenimiento_programado": {
		Nombre:      "Mantenimiento programado próximo",
		Descripcion: "Avisa cuando la fecha de próximo mantenimiento de un equipo está dentro del umbral de días configurado.",
	},
}

// AlertService expone la configuración de reglas y la evaluación periódica.
type AlertService interface {
	ListReglas(ctx context.Context) ([]ReglaAlerta, error)
	UpdateRegla(ctx context.Context, clave string, input ReglaAlertaInput, actorSub string) (*ReglaAlerta, error)
	Evaluate(ctx context.Context, now time.Time) (int, error)
}

// alertRepository abstrae la persistencia de reglas, alertas y outbox para
// probar el servicio sin PostgreSQL.
type alertRepository interface {
	listReglas(ctx context.Context) ([]ReglaAlerta, error)
	updateRegla(ctx context.Context, clave string, activa bool, dias int, actorSub string) (*ReglaAlerta, error)
	evaluateActiveRules(ctx context.Context, now time.Time) (int, error)
}
