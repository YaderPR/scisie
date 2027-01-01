// Package natsbus centraliza la conexión a NATS JetStream y la definición del
// stream de eventos de dominio compartido entre core-api y communication-service.
package natsbus

import (
	"context"
	"errors"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	// StreamName es el stream JetStream donde core-api publica eventos de
	// dominio y communication-service mantiene un consumidor durable.
	StreamName = "SCISIE_EVENTS"
	// CoreSubjects cubre los eventos de alerta emitidos por core-api.
	CoreSubjects = "core.>"
)

// Config agrupa los datos de conexión a NATS.
type Config struct {
	URL      string
	User     string
	Password string
}

// Connect abre una conexión NATS con credenciales opcionales. No reintenta en
// bucle: cada llamador decide cómo reintentar para no bloquear su arranque.
func Connect(cfg Config, name string) (*nats.Conn, error) {
	options := []nats.Option{
		nats.Name(name),
		nats.Timeout(5 * time.Second),
	}
	if cfg.User != "" {
		options = append(options, nats.UserInfo(cfg.User, cfg.Password))
	}
	return nats.Connect(cfg.URL, options...)
}

// EnsureStream crea el stream de eventos si no existe. Si ya existe, comprueba
// que cubra el asunto core.>; no lo recrea para no perder mensajes retenidos.
func EnsureStream(ctx context.Context, js jetstream.JetStream) error {
	info, err := js.Stream(ctx, StreamName)
	if err == nil {
		for _, subject := range info.CachedInfo().Config.Subjects {
			if subject == CoreSubjects || subject == "core.alerta.>" || subject == ">" {
				return nil
			}
		}
		return errors.New("el stream SCISIE_EVENTS existe pero no cubre el asunto core.>")
	}
	if !errors.Is(err, jetstream.ErrStreamNotFound) {
		return err
	}
	_, err = js.CreateStream(ctx, jetstream.StreamConfig{
		Name:       StreamName,
		Subjects:   []string{CoreSubjects},
		Storage:    jetstream.FileStorage,
		Retention:  jetstream.LimitsPolicy,
		Duplicates: 10 * time.Minute,
	})
	if err != nil {
		// Otra instancia pudo crearlo entre la consulta y la creación.
		if _, checkErr := js.Stream(ctx, StreamName); checkErr == nil {
			return nil
		}
		return err
	}
	return nil
}
