package communications

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeEmailQueue struct {
	EmailQueue

	pending     []EntregaCorreo
	sentIDs     []string
	failedCalls []fakeFailure
	pendingErr  error
}

type fakeFailure struct {
	ID    string
	Msg   string
	Next  time.Time
	Final bool
}

func (f *fakeEmailQueue) pendingEmails(context.Context, int) ([]EntregaCorreo, error) {
	if f.pendingErr != nil {
		return nil, f.pendingErr
	}
	return f.pending, nil
}

func (f *fakeEmailQueue) markEmailSent(_ context.Context, id string) error {
	f.sentIDs = append(f.sentIDs, id)
	return nil
}

func (f *fakeEmailQueue) markEmailFailed(_ context.Context, id, message string, next time.Time, final bool) error {
	f.failedCalls = append(f.failedCalls, fakeFailure{ID: id, Msg: message, Next: next, Final: final})
	return nil
}

type fakeMailer struct {
	err   error
	calls int
}

func (m *fakeMailer) Send(context.Context, string, string, string, string) error {
	m.calls++
	return m.err
}

func TestEmailWorkerProcesaExitososYFallidos(t *testing.T) {
	queue := &fakeEmailQueue{pending: []EntregaCorreo{
		{ID: "ok-1", DestinatarioEmail: "a@scisie.local", Asunto: "A", CuerpoHTML: "<p>A</p>", CuerpoTexto: "A", Intentos: 0, MaxIntentos: 5},
		{ID: "fail-1", DestinatarioEmail: "b@scisie.local", Asunto: "B", CuerpoHTML: "<p>B</p>", CuerpoTexto: "B", Intentos: 0, MaxIntentos: 5},
	}}
	worker := NewEmailWorker(queue, &fakeMailer{err: errors.New("SMTP caído")}, time.Second, nil)
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	worker.now = func() time.Time { return now }

	sent, failed, retried, err := worker.ProcessPending(context.Background())
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if sent != 0 || failed != 0 || retried != 2 {
		t.Fatalf("sent=%d failed=%d retried=%d", sent, failed, retried)
	}
	if len(queue.failedCalls) != 2 {
		t.Fatalf("fallos registrados = %d", len(queue.failedCalls))
	}
	first := queue.failedCalls[0]
	if first.Final {
		t.Fatal("el primer intento no debe ser final")
	}
	if first.Next.Sub(now) != 30*time.Second {
		t.Fatalf("backoff = %v; se esperaba 30s", first.Next.Sub(now))
	}
}

func TestEmailWorkerMarcaFallidoAlAgotarIntentos(t *testing.T) {
	queue := &fakeEmailQueue{pending: []EntregaCorreo{
		{ID: "fail-final", DestinatarioEmail: "b@scisie.local", Asunto: "B", Intentos: 4, MaxIntentos: 5},
	}}
	worker := NewEmailWorker(queue, &fakeMailer{err: errors.New("SMTP caído")}, time.Second, nil)
	sent, failed, retried, err := worker.ProcessPending(context.Background())
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if sent != 0 || failed != 1 || retried != 0 {
		t.Fatalf("sent=%d failed=%d retried=%d", sent, failed, retried)
	}
	if len(queue.failedCalls) != 1 || !queue.failedCalls[0].Final {
		t.Fatalf("fallos = %+v", queue.failedCalls)
	}
}

func TestEmailWorkerEnviaExitosamente(t *testing.T) {
	queue := &fakeEmailQueue{pending: []EntregaCorreo{
		{ID: "ok-1", DestinatarioEmail: "a@scisie.local", Asunto: "A", Intentos: 0, MaxIntentos: 5},
	}}
	mailer := &fakeMailer{}
	worker := NewEmailWorker(queue, mailer, time.Second, nil)
	sent, failed, retried, err := worker.ProcessPending(context.Background())
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if sent != 1 || failed != 0 || retried != 0 || mailer.calls != 1 {
		t.Fatalf("sent=%d failed=%d retried=%d calls=%d", sent, failed, retried, mailer.calls)
	}
	if len(queue.sentIDs) != 1 || queue.sentIDs[0] != "ok-1" {
		t.Fatalf("enviados = %v", queue.sentIDs)
	}
}

func TestEmailBackoffAcotado(t *testing.T) {
	if got := emailBackoff(1); got != 30*time.Second {
		t.Fatalf("emailBackoff(1) = %v", got)
	}
	if got := emailBackoff(2); got != 60*time.Second {
		t.Fatalf("emailBackoff(2) = %v", got)
	}
	if got := emailBackoff(20); got != time.Hour {
		t.Fatalf("emailBackoff(20) = %v; se esperaba 1h", got)
	}
}
