package core

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeAlertRepo struct {
	updateCalled bool
	updateArgs   struct {
		clave  string
		activa bool
		dias   int
		actor  string
	}
	updateErr error
	evalCount int
	evalErr   error
}

func (f *fakeAlertRepo) listReglas(context.Context) ([]ReglaAlerta, error) {
	return []ReglaAlerta{{Clave: "garantia_por_vencer", Activa: true, DiasUmbral: 30}}, nil
}

func (f *fakeAlertRepo) updateRegla(_ context.Context, clave string, activa bool, dias int, actorSub string) (*ReglaAlerta, error) {
	f.updateCalled = true
	f.updateArgs.clave = clave
	f.updateArgs.activa = activa
	f.updateArgs.dias = dias
	f.updateArgs.actor = actorSub
	if f.updateErr != nil {
		return nil, f.updateErr
	}
	return &ReglaAlerta{Clave: clave, Activa: activa, DiasUmbral: dias}, nil
}

func (f *fakeAlertRepo) evaluateActiveRules(context.Context, time.Time) (int, error) {
	return f.evalCount, f.evalErr
}

func TestAlertManagerUpdateReglaValidaEntrada(t *testing.T) {
	repo := &fakeAlertRepo{}
	service := newAlertServiceWithRepository(repo, nil)
	active := true

	if _, err := service.UpdateRegla(context.Background(), "desconocida", ReglaAlertaInput{Activa: &active, DiasUmbral: 10}, "admin"); !errors.Is(err, ErrReglaNotFound) {
		t.Fatalf("clave desconocida = %v; se esperaba ErrReglaNotFound", err)
	}
	if _, err := service.UpdateRegla(context.Background(), "garantia_por_vencer", ReglaAlertaInput{DiasUmbral: 10}, "admin"); err == nil {
		t.Fatal("se esperaba error si falta «activa»")
	}
	if _, err := service.UpdateRegla(context.Background(), "garantia_por_vencer", ReglaAlertaInput{Activa: &active, DiasUmbral: 0}, "admin"); err == nil {
		t.Fatal("se esperaba error con umbral 0")
	}
	if _, err := service.UpdateRegla(context.Background(), "garantia_por_vencer", ReglaAlertaInput{Activa: &active, DiasUmbral: 4000}, "admin"); err == nil {
		t.Fatal("se esperaba error con umbral excesivo")
	}
	if _, err := service.UpdateRegla(context.Background(), "garantia_por_vencer", ReglaAlertaInput{Activa: &active, DiasUmbral: 15}, " "); err == nil {
		t.Fatal("se esperaba error si falta el actor")
	}
	if repo.updateCalled {
		t.Fatal("no debía persistirse ninguna actualización inválida")
	}

	rule, err := service.UpdateRegla(context.Background(), "garantia_por_vencer", ReglaAlertaInput{Activa: &active, DiasUmbral: 15}, "admin-1")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if rule.DiasUmbral != 15 || repo.updateArgs.actor != "admin-1" {
		t.Fatalf("regla = %+v, args = %+v", rule, repo.updateArgs)
	}
}

type fakeOutboxRepo struct {
	pending   []EventoOutbox
	published []int64
	failed    []string
	failErr   error
}

func (f *fakeOutboxRepo) pendingOutbox(context.Context, int) ([]EventoOutbox, error) {
	return f.pending, nil
}

func (f *fakeOutboxRepo) markOutboxPublished(_ context.Context, id int64) error {
	f.published = append(f.published, id)
	return nil
}

func (f *fakeOutboxRepo) markOutboxFailed(_ context.Context, id int64, message string, next time.Time) error {
	f.failed = append(f.failed, message)
	if f.failErr != nil {
		return f.failErr
	}
	if next.Before(time.Now().Add(time.Second)) {
		return errors.New("el backoff debía ser futuro")
	}
	return nil
}

type fakePublisher struct {
	published []string
	failOn    string
}

func (p *fakePublisher) Publish(_ context.Context, subject, eventID string, _ []byte) error {
	if p.failOn == subject {
		return errors.New("NATS no disponible")
	}
	p.published = append(p.published, eventID)
	return nil
}

func TestOutboxRelayPublicaYDetieneAnteFallo(t *testing.T) {
	repo := &fakeOutboxRepo{pending: []EventoOutbox{
		{ID: 1, EventID: "e1", Tipo: "core.alerta.garantia_por_vencer", Payload: []byte(`{}`)},
		{ID: 2, EventID: "e2", Tipo: "core.alerta.sin_movimiento", Payload: []byte(`{}`)},
		{ID: 3, EventID: "e3", Tipo: "core.alerta.mantenimiento_programado", Payload: []byte(`{}`)},
	}}
	publisher := &fakePublisher{failOn: "core.alerta.sin_movimiento"}
	relay := newOutboxRelayWithRepository(repo, publisher, nil)

	count, err := relay.PublishPending(context.Background())
	if err == nil {
		t.Fatal("se esperaba error de publicación")
	}
	if count != 1 {
		t.Fatalf("publicados = %d; se esperaba 1", count)
	}
	if len(repo.published) != 1 || repo.published[0] != 1 {
		t.Fatalf("marcados publicados = %v", repo.published)
	}
	if len(repo.failed) != 1 {
		t.Fatalf("fallos registrados = %v", repo.failed)
	}

	retryRepo := &fakeOutboxRepo{pending: repo.pending}
	retryPublisher := &fakePublisher{}
	retryRelay := newOutboxRelayWithRepository(retryRepo, retryPublisher, nil)
	count, err = retryRelay.PublishPending(context.Background())
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if count != 3 || len(retryRepo.published) != 3 {
		t.Fatalf("publicados = %d, marcados = %v", count, retryRepo.published)
	}
}
