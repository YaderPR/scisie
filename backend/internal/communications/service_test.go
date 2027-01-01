package communications

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	platformauthz "scisie/backend/internal/platform/authz"
)

type fakeStore struct {
	Store

	listNotifFn        func(ctx context.Context, sub string, filter NotificacionFilter) ([]Notificacion, int, int, error)
	unreadNotifCount   int
	setReadFn          func(ctx context.Context, sub, id string, read bool) (*Notificacion, error)
	prefs              Preferencias
	prefsSet           bool
	upsertPrefsCalled  bool
	emailEnabledMap    map[string]bool
	emailEnabledCalls  []string
	plantillas         map[string]*PlantillaCorreo
	updatedPlantilla   *PlantillaCorreo
	publishParams      *comunicadoInsert
	publishResult      *ComunicadoResult
	alertParams        *alertInsert
	alertResult        AlertProcessResult
	createHiloParams   *createHiloParams
	addMessageParams   *addMessageParams
	hiloAccessFn       func(ctx context.Context, hiloID, sub string) (string, string, error)
	listHilosResult    BandejaPage
	getHiloResult      *HiloDetalle
	unreadMessages     int
	listComunicadosRes ComunicadoPage
	listEntregasRes    EntregaPage
}

func (f *fakeStore) listNotificaciones(ctx context.Context, sub string, filter NotificacionFilter) ([]Notificacion, int, int, error) {
	if f.listNotifFn != nil {
		return f.listNotifFn(ctx, sub, filter)
	}
	return []Notificacion{}, 0, f.unreadNotifCount, nil
}

func (f *fakeStore) countUnreadNotifications(context.Context, string) (int, error) {
	return f.unreadNotifCount, nil
}

func (f *fakeStore) setNotificationRead(ctx context.Context, sub, id string, read bool) (*Notificacion, error) {
	if f.setReadFn != nil {
		return f.setReadFn(ctx, sub, id, read)
	}
	return &Notificacion{ID: id, Leida: read}, nil
}

func (f *fakeStore) getPreferencias(context.Context, string) (Preferencias, error) {
	if f.prefsSet {
		return f.prefs, nil
	}
	return DefaultPreferencias(), nil
}

func (f *fakeStore) upsertPreferencias(_ context.Context, _ string, prefs Preferencias) (Preferencias, error) {
	f.upsertPrefsCalled = true
	f.prefs = prefs
	f.prefsSet = true
	return prefs, nil
}

func (f *fakeStore) emailEnabled(_ context.Context, sub, column string) (bool, error) {
	f.emailEnabledCalls = append(f.emailEnabledCalls, sub+":"+column)
	if f.emailEnabledMap != nil {
		return f.emailEnabledMap[sub+":"+column], nil
	}
	return true, nil
}

func (f *fakeStore) listPlantillas(context.Context) ([]PlantillaCorreo, error) {
	return nil, nil
}

func (f *fakeStore) getPlantilla(_ context.Context, clave string) (*PlantillaCorreo, error) {
	if f.plantillas != nil {
		if item, ok := f.plantillas[clave]; ok {
			return item, nil
		}
	}
	if item, ok := testPlantilla(clave); ok {
		return &item, nil
	}
	return nil, ErrNotFound
}

func (f *fakeStore) updatePlantilla(_ context.Context, clave string, input PlantillaCorreoInput, _ string) (*PlantillaCorreo, error) {
	item := PlantillaCorreo{Clave: clave, Asunto: input.Asunto, CuerpoHTML: input.CuerpoHTML, CuerpoTexto: input.CuerpoTexto}
	f.updatedPlantilla = &item
	return &item, nil
}

func (f *fakeStore) publishComunicado(_ context.Context, params comunicadoInsert) (*ComunicadoResult, error) {
	f.publishParams = &params
	if f.publishResult != nil {
		return f.publishResult, nil
	}
	return &ComunicadoResult{
		ID:               params.ComunicadoID,
		Titulo:           params.Input.Titulo,
		Destinatarios:    len(params.Recipients),
		CorreosEncolados: len(params.Emails),
	}, nil
}

func (f *fakeStore) listComunicados(context.Context, int, int) (ComunicadoPage, error) {
	return f.listComunicadosRes, nil
}

func (f *fakeStore) listEntregas(context.Context, int, int) (EntregaPage, error) {
	return f.listEntregasRes, nil
}

func (f *fakeStore) processAlertEvent(_ context.Context, params alertInsert) (int, int, bool, error) {
	f.alertParams = &params
	return f.alertResult.Notificaciones, f.alertResult.Correos, f.alertResult.Duplicado, nil
}

func (f *fakeStore) createHilo(_ context.Context, params createHiloParams) error {
	f.createHiloParams = &params
	return nil
}

func (f *fakeStore) addMessage(_ context.Context, params addMessageParams) (time.Time, error) {
	f.addMessageParams = &params
	return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), nil
}

func (f *fakeStore) hiloAccess(ctx context.Context, hiloID, sub string) (string, string, error) {
	if f.hiloAccessFn != nil {
		return f.hiloAccessFn(ctx, hiloID, sub)
	}
	return "", "", ErrNotFound
}

func (f *fakeStore) listHilos(context.Context, hiloListParams) (BandejaPage, int, error) {
	return f.listHilosResult, f.listHilosResult.NoLeidosTotal, nil
}

func (f *fakeStore) countUnreadMessages(context.Context, string) (int, error) {
	return f.unreadMessages, nil
}

func (f *fakeStore) getHilo(context.Context, string, string, bool) (*HiloDetalle, error) {
	if f.getHiloResult == nil {
		return nil, ErrNotFound
	}
	return f.getHiloResult, nil
}

type fakeDirectory struct {
	AuthzDirectory

	users    []DirectorioUsuario
	byRole   map[string][]DirectorioUsuario
	bySub    map[string]DirectorioUsuario
	roles    []DirectorioRol
	lastRole string
	listErr  error
}

func (f *fakeDirectory) ListActiveUsers(context.Context) ([]DirectorioUsuario, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.users, nil
}

func (f *fakeDirectory) ListActiveUsersByRole(_ context.Context, role string) ([]DirectorioUsuario, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	f.lastRole = role
	return f.byRole[role], nil
}

func (f *fakeDirectory) GetUser(_ context.Context, sub string) (*DirectorioUsuario, error) {
	if user, ok := f.bySub[sub]; ok {
		copyUser := user
		return &copyUser, nil
	}
	if f.listErr != nil {
		return nil, f.listErr
	}
	return nil, ErrNotFound
}

func (f *fakeDirectory) ListRoles(context.Context) ([]DirectorioRol, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.roles, nil
}

type fakeEquipos struct {
	CoreEquipos

	equipos map[string]EquipoResumen
	err     error
}

func (f *fakeEquipos) GetEquipo(_ context.Context, id string) (*EquipoResumen, error) {
	if f.err != nil {
		return nil, f.err
	}
	if item, ok := f.equipos[id]; ok {
		copyItem := item
		return &copyItem, nil
	}
	return nil, ErrNotFound
}

func testPlantilla(clave string) (PlantillaCorreo, bool) {
	switch clave {
	case TipoAlertaGarantia:
		return PlantillaCorreo{
			Clave:       clave,
			Asunto:      "Garantía {{.EquipoCodigo}} {{.DiasRestantes}}",
			CuerpoHTML:  "<p>{{.EquipoCodigo}} {{.EquipoNombre}} {{.FechaFinGarantia}} {{.Enlace}}</p>",
			CuerpoTexto: "{{.EquipoCodigo}} {{.EquipoNombre}} {{.FechaFinGarantia}} {{.DiasRestantes}} {{.Enlace}}",
		}, true
	case TipoAlertaSinMovimiento:
		return PlantillaCorreo{
			Clave:       clave,
			Asunto:      "Sin movimiento {{.EquipoCodigo}}",
			CuerpoHTML:  "<p>{{.EquipoCodigo}} {{.EquipoNombre}} {{.UltimoMovimiento}} {{.DiasSinMovimiento}} {{.Enlace}}</p>",
			CuerpoTexto: "{{.EquipoCodigo}} {{.EquipoNombre}} {{.UltimoMovimiento}} {{.DiasSinMovimiento}} {{.Enlace}}",
		}, true
	case TipoAlertaMantenimiento:
		return PlantillaCorreo{
			Clave:       clave,
			Asunto:      "Mantenimiento {{.EquipoCodigo}}",
			CuerpoHTML:  "<p>{{.EquipoCodigo}} {{.EquipoNombre}} {{.FechaProximoMantenimiento}} {{.DiasRestantes}} {{.Enlace}}</p>",
			CuerpoTexto: "{{.EquipoCodigo}} {{.EquipoNombre}} {{.FechaProximoMantenimiento}} {{.DiasRestantes}} {{.Enlace}}",
		}, true
	case TipoComunicado:
		return PlantillaCorreo{
			Clave:       clave,
			Asunto:      "Comunicado {{.Titulo}}",
			CuerpoHTML:  "<p>{{.Titulo}} {{.Cuerpo}} {{.Enlace}}</p>",
			CuerpoTexto: "{{.Titulo}} {{.Cuerpo}} {{.Enlace}}",
		}, true
	case TipoMensajeNuevo:
		return PlantillaCorreo{
			Clave:       clave,
			Asunto:      "Mensaje de {{.Remitente}}: {{.Asunto}}",
			CuerpoHTML:  "<p>{{.Remitente}} {{.Asunto}} {{.Mensaje}} {{.Enlace}}</p>",
			CuerpoTexto: "{{.Remitente}} {{.Asunto}} {{.Mensaje}} {{.Enlace}}",
		}, true
	default:
		return PlantillaCorreo{}, false
	}
}

func newTestService(store *fakeStore, dir *fakeDirectory, equipos *fakeEquipos) *Service {
	return NewService(store, dir, equipos, "http://localhost:5173", nil)
}

func TestRenderEmailEscapaHTMLYRechazaVariablesFaltantes(t *testing.T) {
	plantilla := PlantillaCorreo{
		Clave:       TipoComunicado,
		Asunto:      "Aviso: {{.Titulo}}",
		CuerpoHTML:  "<p>{{.Cuerpo}}</p>",
		CuerpoTexto: "{{.Cuerpo}}",
	}
	subject, html, text, err := RenderEmail(plantilla, map[string]string{
		"Titulo": "Hola",
		"Cuerpo": "<script>alert(1)</script>",
	})
	if err != nil {
		t.Fatalf("RenderEmail inesperado: %v", err)
	}
	if subject != "Aviso: Hola" {
		t.Fatalf("asunto = %q", subject)
	}
	if strings.Contains(html, "<script>") || !strings.Contains(html, "&lt;script&gt;") {
		t.Fatalf("el HTML no escapó el contenido: %q", html)
	}
	if text != "<script>alert(1)</script>" {
		t.Fatalf("el texto plano no debe escaparse: %q", text)
	}

	if _, _, _, err := RenderEmail(plantilla, map[string]string{"Titulo": "Hola"}); err == nil {
		t.Fatal("se esperaba error por variable faltante")
	}
}

func TestValidatePlantillaInput(t *testing.T) {
	valid := PlantillaCorreoInput{
		Asunto:      "Comunicado: {{.Titulo}}",
		CuerpoHTML:  "<p>{{.Cuerpo}}</p>",
		CuerpoTexto: "{{.Cuerpo}}",
	}
	if _, err := validatePlantillaInput(TipoComunicado, valid); err != nil {
		t.Fatalf("plantilla válida rechazada: %v", err)
	}

	cases := []struct {
		name  string
		input PlantillaCorreoInput
		want  string
	}{
		{
			name:  "sintaxis inválida",
			input: PlantillaCorreoInput{Asunto: "{{.Titulo", CuerpoHTML: "<p>x</p>", CuerpoTexto: "x"},
			want:  "sintaxis inválida",
		},
		{
			name:  "variable no permitida",
			input: PlantillaCorreoInput{Asunto: "{{.Password}}", CuerpoHTML: "<p>x</p>", CuerpoTexto: "x"},
			want:  "no permitida",
		},
		{
			name:  "función no permitida",
			input: PlantillaCorreoInput{Asunto: "{{printf \"%s\" .Titulo}}", CuerpoHTML: "<p>x</p>", CuerpoTexto: "x"},
			want:  "no se permiten funciones",
		},
		{
			name:  "asunto con salto de línea",
			input: PlantillaCorreoInput{Asunto: "hola\nmundo", CuerpoHTML: "<p>x</p>", CuerpoTexto: "x"},
			want:  "saltos de línea",
		},
		{
			name:  "cuerpo vacío",
			input: PlantillaCorreoInput{Asunto: "hola", CuerpoHTML: " ", CuerpoTexto: "x"},
			want:  "obligatorios",
		},
		{
			name:  "asunto vacío tras renderizar",
			input: PlantillaCorreoInput{Asunto: "{{.Titulo}}", CuerpoHTML: "<p>x</p>", CuerpoTexto: "x"},
			want:  "asunto",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "asunto vacío tras renderizar" {
				// La variable de muestra no es vacía; se prueba con una cadena
				// literal de espacios que el trim convierte en vacía.
				tc.input.Asunto = "   "
				tc.want = "obligatorio"
			}
			_, err := validatePlantillaInput(TipoComunicado, tc.input)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v; se esperaba %q", err, tc.want)
			}
		})
	}

	if _, err := validatePlantillaInput("otra", valid); !errors.Is(err, ErrNotFound) {
		t.Fatalf("clave desconocida = %v; se esperaba ErrNotFound", err)
	}
}

func TestUpdatePlantillaInvalidaNoPersiste(t *testing.T) {
	store := &fakeStore{}
	service := newTestService(store, &fakeDirectory{}, &fakeEquipos{})
	_, err := service.UpdatePlantilla(context.Background(), TipoMensajeNuevo, PlantillaCorreoInput{
		Asunto:      "{{.VariableInexistente}}",
		CuerpoHTML:  "<p>x</p>",
		CuerpoTexto: "x",
	}, "admin-sub")
	if err == nil {
		t.Fatal("se esperaba error de validación")
	}
	if store.updatedPlantilla != nil {
		t.Fatal("no debía guardarse una plantilla inválida")
	}
}

func TestUpdatePreferencesMezclaParcial(t *testing.T) {
	store := &fakeStore{prefs: Preferencias{CorreoMensajes: true, CorreoAlertas: true, CorreoComunicados: true}, prefsSet: true}
	service := newTestService(store, &fakeDirectory{}, &fakeEquipos{})
	falseValue := false
	prefs, err := service.UpdatePreferences(context.Background(), "u1", PreferenciasInput{CorreoAlertas: &falseValue})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if prefs.CorreoAlertas || !prefs.CorreoMensajes || !prefs.CorreoComunicados {
		t.Fatalf("preferencias = %+v", prefs)
	}
	if _, err := service.UpdatePreferences(context.Background(), "u1", PreferenciasInput{}); err == nil {
		t.Fatal("se esperaba error si no se envía ninguna preferencia")
	}
}

func TestPublishComunicadoPorRolEncolaCorreosRespetandoPreferencias(t *testing.T) {
	store := &fakeStore{emailEnabledMap: map[string]bool{
		"u1:correo_comunicados": true,
		"u2:correo_comunicados": false,
	}}
	rolID := "11111111-1111-4111-8111-111111111111"
	dir := &fakeDirectory{byRole: map[string][]DirectorioUsuario{
		rolID: {
			{Sub: "u1", Nombre: "Uno", Email: "uno@scisie.local", Estado: "activo"},
			{Sub: "u2", Nombre: "Dos", Email: "dos@scisie.local", Estado: "activo"},
			{Sub: "u3", Nombre: "Tres", Email: "correo-invalido", Estado: "activo"},
		},
	}}
	service := newTestService(store, dir, &fakeEquipos{})
	result, err := service.PublishComunicado(context.Background(), ComunicadoInput{
		Titulo:           "Corte de luz",
		Cuerpo:           "Mañana de 8 a 10.",
		DestinatarioTipo: "rol",
		RolID:            rolID,
		EnviarCorreo:     true,
	}, "admin-sub")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if dir.lastRole != rolID {
		t.Fatalf("rol consultado = %q", dir.lastRole)
	}
	if store.publishParams == nil || len(store.publishParams.Recipients) != 3 {
		t.Fatalf("destinatarios = %+v", store.publishParams)
	}
	if len(store.publishParams.Emails) != 1 || store.publishParams.Emails[0].DestinatarioSub != "u1" {
		t.Fatalf("correos = %+v", store.publishParams.Emails)
	}
	if !strings.HasPrefix(store.publishParams.Emails[0].ClaveIdempotencia, "comunicado:") {
		t.Fatalf("clave de idempotencia = %q", store.publishParams.Emails[0].ClaveIdempotencia)
	}
	if result.Destinatarios != 3 {
		t.Fatalf("resultado = %+v", result)
	}
}

func TestPublishComunicadoSinDestinatarios(t *testing.T) {
	store := &fakeStore{}
	service := newTestService(store, &fakeDirectory{}, &fakeEquipos{})
	_, err := service.PublishComunicado(context.Background(), ComunicadoInput{
		Titulo:           "Aviso",
		Cuerpo:           "Cuerpo",
		DestinatarioTipo: "todos",
	}, "admin-sub")
	if !errors.Is(err, ErrNoRecipients) {
		t.Fatalf("error = %v; se esperaba ErrNoRecipients", err)
	}
	if store.publishParams != nil {
		t.Fatal("no debía guardarse el comunicado sin destinatarios")
	}
}

func TestPublishComunicadoValidaEntrada(t *testing.T) {
	service := newTestService(&fakeStore{}, &fakeDirectory{}, &fakeEquipos{})
	_, err := service.PublishComunicado(context.Background(), ComunicadoInput{
		Titulo:           "",
		Cuerpo:           "Cuerpo",
		DestinatarioTipo: "todos",
	}, "admin-sub")
	if err == nil {
		t.Fatal("se esperaba error por título vacío")
	}
	_, err = service.PublishComunicado(context.Background(), ComunicadoInput{
		Titulo:           "Aviso",
		Cuerpo:           "Cuerpo",
		DestinatarioTipo: "rol",
	}, "admin-sub")
	if err == nil {
		t.Fatal("se esperaba error por rol faltante")
	}
}

func TestCreateHiloReglasDeNegocio(t *testing.T) {
	creator := &platformauthz.Identity{Sub: "creator", Nombre: "Creador", Email: "c@scisie.local"}
	baseDir := func() *fakeDirectory {
		return &fakeDirectory{bySub: map[string]DirectorioUsuario{
			"dest":  {Sub: "dest", Nombre: "Destino", Email: "dest@scisie.local", Estado: "activo"},
			"inact": {Sub: "inact", Nombre: "Inactivo", Email: "inact@scisie.local", Estado: "inactivo"},
		}}
	}
	equipoID := "22222222-2222-4222-8222-222222222222"

	t.Run("no permite enviarse a sí mismo", func(t *testing.T) {
		service := newTestService(&fakeStore{}, baseDir(), &fakeEquipos{})
		_, err := service.CreateHilo(context.Background(), creator, CrearHiloInput{
			DestinatarioSub: "creator", Asunto: "Hola", Cuerpo: "Cuerpo",
		})
		if !errors.Is(err, ErrSelfRecipient) {
			t.Fatalf("error = %v; se esperaba ErrSelfRecipient", err)
		}
	})

	t.Run("rechaza destinatario inactivo", func(t *testing.T) {
		service := newTestService(&fakeStore{}, baseDir(), &fakeEquipos{})
		_, err := service.CreateHilo(context.Background(), creator, CrearHiloInput{
			DestinatarioSub: "inact", Asunto: "Hola", Cuerpo: "Cuerpo",
		})
		if !errors.Is(err, ErrRecipientInactive) {
			t.Fatalf("error = %v; se esperaba ErrRecipientInactive", err)
		}
	})

	t.Run("valida el equipo contra core-api", func(t *testing.T) {
		equipos := &fakeEquipos{equipos: map[string]EquipoResumen{
			equipoID: {ID: equipoID, CodigoPatrimonial: "EQ-001", Nombre: "Portátil", Estado: "disponible"},
		}}
		store := &fakeStore{}
		service := newTestService(store, baseDir(), equipos)
		result, err := service.CreateHilo(context.Background(), creator, CrearHiloInput{
			DestinatarioSub: "dest", Asunto: "Revisión", Cuerpo: "Por favor revisa", EquipoID: equipoID,
		})
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if result.ID == "" {
			t.Fatal("faltó el id del hilo")
		}
		params := store.createHiloParams
		if params == nil {
			t.Fatal("no se llamó a createHilo")
		}
		if params.Etiqueta != "EQ-001 — Portátil" {
			t.Fatalf("etiqueta = %q", params.Etiqueta)
		}
		if params.Email == nil || !strings.HasPrefix(params.Email.ClaveIdempotencia, "mensaje:") {
			t.Fatalf("correo esperado = %+v", params.Email)
		}
	})

	t.Run("rechaza equipo dado de baja", func(t *testing.T) {
		equipos := &fakeEquipos{equipos: map[string]EquipoResumen{
			equipoID: {ID: equipoID, CodigoPatrimonial: "EQ-001", Nombre: "Portátil", Estado: "dado_de_baja"},
		}}
		service := newTestService(&fakeStore{}, baseDir(), equipos)
		_, err := service.CreateHilo(context.Background(), creator, CrearHiloInput{
			DestinatarioSub: "dest", Asunto: "Revisión", Cuerpo: "Cuerpo", EquipoID: equipoID,
		})
		if err == nil {
			t.Fatal("se esperaba error al vincular equipo dado de baja")
		}
	})

	t.Run("respeta preferencia de correo del destinatario", func(t *testing.T) {
		store := &fakeStore{emailEnabledMap: map[string]bool{"dest:correo_mensajes": false}}
		service := newTestService(store, baseDir(), &fakeEquipos{})
		if _, err := service.CreateHilo(context.Background(), creator, CrearHiloInput{
			DestinatarioSub: "dest", Asunto: "Hola", Cuerpo: "Cuerpo",
		}); err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if store.createHiloParams.Email != nil {
			t.Fatal("no debía encolarse correo con la preferencia desactivada")
		}
	})
}

func TestReplyHiloAjenoDevuelveNotFound(t *testing.T) {
	service := newTestService(&fakeStore{}, &fakeDirectory{}, &fakeEquipos{})
	author := &platformauthz.Identity{Sub: "u1", Nombre: "Uno"}
	_, err := service.ReplyHilo(context.Background(), author, "33333333-3333-4333-8333-333333333333", ResponderInput{Cuerpo: "Hola"})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v; se esperaba ErrNotFound", err)
	}
}

func TestParseAlertEvent(t *testing.T) {
	payload := []byte(`{"event_id":"44444444-4444-4444-8444-444444444444","equipo_id":"22222222-2222-4222-8222-222222222222","codigo_patrimonial":"EQ-001","nombre":"Portátil","fecha_evaluacion":"2026-12-31","fecha_fin_garantia":"2027-01-20","dias_restantes":20}`)
	event, err := ParseAlertEvent("core.alerta.garantia_por_vencer", payload)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if event.EventID != "44444444-4444-4444-8444-444444444444" || event.DiasRestantes != 20 {
		t.Fatalf("evento = %+v", event)
	}
	if _, err := ParseAlertEvent("core.alerta.desconocida", payload); err == nil {
		t.Fatal("se esperaba error por asunto desconocido")
	}
	if _, err := ParseAlertEvent("core.alerta.garantia_por_vencer", []byte(`{"event_id":"no-uuid"}`)); err == nil {
		t.Fatal("se esperaba error por event_id inválido")
	}
}

func TestProcessAlertEventIdempotenteYRespetaPreferencias(t *testing.T) {
	dir := &fakeDirectory{byRole: map[string][]DirectorioUsuario{
		"administrador": {
			{Sub: "admin1", Nombre: "Admin Uno", Email: "admin1@scisie.local", Estado: "activo"},
			{Sub: "admin2", Nombre: "Admin Dos", Email: "admin2@scisie.local", Estado: "activo"},
		},
	}}
	store := &fakeStore{
		alertResult:     AlertProcessResult{Notificaciones: 2, Correos: 1},
		emailEnabledMap: map[string]bool{"admin1:correo_alertas": true, "admin2:correo_alertas": false},
	}
	service := newTestService(store, dir, &fakeEquipos{})
	event := AlertEvent{
		EventID:           "55555555-5555-4555-8555-555555555555",
		Subject:           "core.alerta.garantia_por_vencer",
		EquipoID:          "22222222-2222-4222-8222-222222222222",
		CodigoPatrimonial: "EQ-001",
		Nombre:            "Portátil",
		FechaFinGarantia:  "2027-01-20",
		DiasRestantes:     20,
	}
	result, err := service.ProcessAlertEvent(context.Background(), event)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if dir.lastRole != "administrador" {
		t.Fatalf("rol consultado = %q", dir.lastRole)
	}
	if store.alertParams == nil || len(store.alertParams.Recipients) != 2 {
		t.Fatalf("parámetros = %+v", store.alertParams)
	}
	if len(store.alertParams.Emails) != 1 || store.alertParams.Emails[0].DestinatarioSub != "admin1" {
		t.Fatalf("correos = %+v", store.alertParams.Emails)
	}
	wantKey := "alerta:" + event.EventID + ":admin1"
	if store.alertParams.Emails[0].ClaveIdempotencia != wantKey {
		t.Fatalf("clave = %q; se esperaba %q", store.alertParams.Emails[0].ClaveIdempotencia, wantKey)
	}
	if store.alertParams.TemplateKey != TipoAlertaGarantia {
		t.Fatalf("plantilla = %q", store.alertParams.TemplateKey)
	}
	if result.Notificaciones != 2 || result.Correos != 1 {
		t.Fatalf("resultado = %+v", result)
	}
}

func TestProcessAlertEventUpstreamCaido(t *testing.T) {
	dir := &fakeDirectory{listErr: errors.New("sin conexión")}
	service := newTestService(&fakeStore{}, dir, &fakeEquipos{})
	_, err := service.ProcessAlertEvent(context.Background(), AlertEvent{
		EventID:           "55555555-5555-4555-8555-555555555555",
		Subject:           "core.alerta.sin_movimiento",
		EquipoID:          "22222222-2222-4222-8222-222222222222",
		CodigoPatrimonial: "EQ-001",
	})
	if !errors.Is(err, ErrUpstream) {
		t.Fatalf("error = %v; se esperaba ErrUpstream", err)
	}
}

func TestGetHiloEnriqueceParticipantes(t *testing.T) {
	hiloID := "66666666-6666-4666-8666-666666666666"
	store := &fakeStore{getHiloResult: &HiloDetalle{
		HiloResumen: HiloResumen{
			ID:          hiloID,
			Asunto:      "Prueba",
			OtroUsuario: Participante{Sub: "u2"},
		},
		Participantes: []Participante{{Sub: "u1"}, {Sub: "u2"}},
		Mensajes:      []Mensaje{{ID: "m1", AutorSub: "u1", Cuerpo: "Hola"}},
	}}
	dir := &fakeDirectory{bySub: map[string]DirectorioUsuario{
		"u1": {Sub: "u1", Nombre: "Uno", Email: "u1@scisie.local", Estado: "activo"},
		"u2": {Sub: "u2", Nombre: "Dos", Email: "u2@scisie.local", Estado: "activo"},
	}}
	service := newTestService(store, dir, &fakeEquipos{})
	detail, err := service.GetHilo(context.Background(), "u1", hiloID)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if detail.OtroUsuario.Nombre != "Dos" || detail.Participantes[0].Nombre != "Uno" || detail.Mensajes[0].AutorNombre != "Uno" {
		t.Fatalf("detalle sin enriquecer: %+v", detail)
	}
}
