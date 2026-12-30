package core

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	platformauthz "scisie/backend/internal/platform/authz"
)

const testEquipoID = "11111111-1111-4111-8111-111111111111"

type fakeEquiposService struct {
	listEquiposFn        func(ctx context.Context, filter EquipoListFilter) (EquipoPage, error)
	getEquipoFn          func(ctx context.Context, id string) (*Equipo, error)
	createEquipoFn       func(ctx context.Context, input EquipoInput, actorSub string) (*Equipo, error)
	updateEquipoFn       func(ctx context.Context, id string, input EquipoInput, actorSub string) (*Equipo, error)
	darDeBajaEquipoFn    func(ctx context.Context, id, actorSub string) (*Equipo, error)
	agregarObservacionFn func(ctx context.Context, id, observacion, actorSub string) (*Movimiento, error)
	listMovimientosFn    func(ctx context.Context, equipoID string, filter MovimientoListFilter) (MovimientoPage, error)
}

func (f *fakeEquiposService) ListEquipos(ctx context.Context, filter EquipoListFilter) (EquipoPage, error) {
	if f.listEquiposFn != nil {
		return f.listEquiposFn(ctx, filter)
	}
	return EquipoPage{
		Equipos: []Equipo{{ID: testEquipoID, CodigoPatrimonial: "EQ-001", Nombre: "Laptop", Estado: EstadoOperativo}},
		Total:   1, Pagina: 1, PorPagina: 10, TotalPaginas: 1,
	}, nil
}

func (f *fakeEquiposService) GetEquipo(ctx context.Context, id string) (*Equipo, error) {
	if f.getEquipoFn != nil {
		return f.getEquipoFn(ctx, id)
	}
	return &Equipo{ID: id, CodigoPatrimonial: "EQ-001", Nombre: "Laptop", Estado: EstadoOperativo}, nil
}

func (f *fakeEquiposService) CreateEquipo(ctx context.Context, input EquipoInput, actorSub string) (*Equipo, error) {
	if f.createEquipoFn != nil {
		return f.createEquipoFn(ctx, input, actorSub)
	}
	return &Equipo{
		ID: testEquipoID, CodigoPatrimonial: input.CodigoPatrimonial, Nombre: input.Nombre,
		CategoriaID: input.CategoriaID, Estado: input.Estado, UbicacionID: input.UbicacionID,
		DepartamentoID: input.DepartamentoID, ResponsableID: input.ResponsableID,
		Observaciones: input.Observaciones, CreadoPorSub: actorSub,
	}, nil
}

func (f *fakeEquiposService) UpdateEquipo(ctx context.Context, id string, input EquipoInput, actorSub string) (*Equipo, error) {
	if f.updateEquipoFn != nil {
		return f.updateEquipoFn(ctx, id, input, actorSub)
	}
	return &Equipo{
		ID: id, CodigoPatrimonial: input.CodigoPatrimonial, Nombre: input.Nombre,
		Estado: input.Estado, ActualizadoPorSub: actorSub,
	}, nil
}

func (f *fakeEquiposService) DarDeBajaEquipo(ctx context.Context, id, actorSub string) (*Equipo, error) {
	if f.darDeBajaEquipoFn != nil {
		return f.darDeBajaEquipoFn(ctx, id, actorSub)
	}
	return &Equipo{ID: id, CodigoPatrimonial: "EQ-001", Nombre: "Laptop", Estado: EstadoDadoDeBaja, ActualizadoPorSub: actorSub}, nil
}

func (f *fakeEquiposService) AgregarObservacion(ctx context.Context, id, observacion, actorSub string) (*Movimiento, error) {
	if f.agregarObservacionFn != nil {
		return f.agregarObservacionFn(ctx, id, observacion, actorSub)
	}
	return &Movimiento{ID: "mov-1", EquipoID: id, Tipo: "observacion", Observaciones: observacion, UsuarioSub: actorSub}, nil
}

func (f *fakeEquiposService) ListMovimientos(ctx context.Context, equipoID string, filter MovimientoListFilter) (MovimientoPage, error) {
	if f.listMovimientosFn != nil {
		return f.listMovimientosFn(ctx, equipoID, filter)
	}
	return MovimientoPage{
		Movimientos: []Movimiento{{ID: "mov-1", EquipoID: equipoID, Tipo: "estado", ValorAnterior: "Operativo", ValorNuevo: "En reparación"}},
		Total:       1, Pagina: 1, PorPagina: 10, TotalPaginas: 1,
	}, nil
}

func validEquipoJSON() string {
	return `{
		"codigo_patrimonial": "EQ-0001",
		"nombre": "Laptop",
		"categoria_id": "11111111-1111-4111-8111-111111111111",
		"marca": "Dell",
		"modelo": "Latitude",
		"estado": "operativo",
		"ubicacion_id": "22222222-2222-4222-8222-222222222222",
		"departamento_id": "33333333-3333-4333-8333-333333333333",
		"responsable_id": "44444444-4444-4444-8444-444444444444",
		"fecha_adquisicion": "2025-01-15",
		"fecha_fin_garantia": "2028-01-15",
		"fecha_proximo_mantenimiento": "2026-06-01",
		"observaciones": "Equipo nuevo"
	}`
}

func TestEquiposExigenJWTYUsuarioActivo(t *testing.T) {
	env := newCoreTestEnv(t)

	rec := env.request(t, http.MethodGet, "/equipos", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("sin token: estado = %d; se esperaba 401", rec.Code)
	}
	if env.authorizer.calls != 0 {
		t.Fatal("no se debía consultar authz-service sin token")
	}

	rec = env.request(t, http.MethodGet, "/equipos", "", "token-no-jwt")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("token inválido: estado = %d; se esperaba 401", rec.Code)
	}

	token := env.signer.token(t, time.Now())
	env.authorizer.identity = identityWith("equipos.ver")

	env.authorizer.err = platformauthz.ErrUnauthorized
	if rec := env.request(t, http.MethodGet, "/equipos", "", token); rec.Code != http.StatusUnauthorized {
		t.Fatalf("authz 401: estado = %d", rec.Code)
	}

	env.authorizer.err = platformauthz.ErrInactive
	rec = env.request(t, http.MethodGet, "/equipos", "", token)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "usuario inactivo") {
		t.Fatalf("usuario inactivo: estado = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}

	env.authorizer.err = platformauthz.ErrUnavailable
	if rec := env.request(t, http.MethodGet, "/equipos", "", token); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("authz caído: estado = %d; se esperaba 503", rec.Code)
	}

	env.authorizer.err = nil
	rec = env.request(t, http.MethodGet, "/equipos", "", token)
	if rec.Code != http.StatusOK {
		t.Fatalf("petición válida: estado = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}
	if env.authorizer.lastToken != token {
		t.Fatal("el autorizador debe recibir el mismo token Bearer de la petición")
	}
}

func TestEquiposRespetanPermisos(t *testing.T) {
	env := newCoreTestEnv(t)
	token := env.signer.token(t, time.Now())
	const id = testEquipoID

	// Solo equipos.ver: lectura completa, ninguna escritura.
	env.authorizer.identity = identityWith("equipos.ver")
	for _, path := range []string{"/equipos", "/equipos/" + id, "/equipos/" + id + "/movimientos"} {
		if rec := env.request(t, http.MethodGet, path, "", token); rec.Code != http.StatusOK {
			t.Fatalf("GET %s con equipos.ver: estado = %d, cuerpo = %s", path, rec.Code, rec.Body.String())
		}
	}
	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/equipos", validEquipoJSON()},
		{http.MethodPut, "/equipos/" + id, validEquipoJSON()},
		{http.MethodPost, "/equipos/" + id + "/baja", `{"confirmar":true}`},
		{http.MethodPost, "/equipos/" + id + "/observaciones", `{"observaciones":"nota"}`},
	} {
		if rec := env.request(t, tc.method, tc.path, tc.body, token); rec.Code != http.StatusForbidden {
			t.Fatalf("%s %s con equipos.ver: estado = %d; se esperaba 403", tc.method, tc.path, rec.Code)
		}
	}

	// Sin permisos: ni lectura.
	env.authorizer.identity = identityWith()
	if rec := env.request(t, http.MethodGet, "/equipos", "", token); rec.Code != http.StatusForbidden {
		t.Fatalf("GET sin permisos: estado = %d; se esperaba 403", rec.Code)
	}

	// equipos.crear solo permite crear.
	env.authorizer.identity = identityWith("equipos.crear")
	if rec := env.request(t, http.MethodPost, "/equipos", validEquipoJSON(), token); rec.Code != http.StatusCreated {
		t.Fatalf("POST con equipos.crear: estado = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}
	if rec := env.request(t, http.MethodGet, "/equipos", "", token); rec.Code != http.StatusForbidden {
		t.Fatalf("GET con solo equipos.crear: estado = %d; se esperaba 403", rec.Code)
	}
	if rec := env.request(t, http.MethodPost, "/equipos/"+id+"/baja", `{"confirmar":true}`, token); rec.Code != http.StatusForbidden {
		t.Fatalf("baja con equipos.crear: estado = %d; se esperaba 403", rec.Code)
	}

	// equipos.editar permite editar y observar, pero no dar de baja.
	env.authorizer.identity = identityWith("equipos.editar")
	if rec := env.request(t, http.MethodPut, "/equipos/"+id, validEquipoJSON(), token); rec.Code != http.StatusOK {
		t.Fatalf("PUT con equipos.editar: estado = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}
	if rec := env.request(t, http.MethodPost, "/equipos/"+id+"/observaciones", `{"observaciones":"nota"}`, token); rec.Code != http.StatusCreated {
		t.Fatalf("observación con equipos.editar: estado = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}
	if rec := env.request(t, http.MethodPost, "/equipos/"+id+"/baja", `{"confirmar":true}`, token); rec.Code != http.StatusForbidden {
		t.Fatalf("baja con equipos.editar: estado = %d; se esperaba 403", rec.Code)
	}

	// equipos.dar_baja solo permite la baja dedicada.
	env.authorizer.identity = identityWith("equipos.dar_baja")
	if rec := env.request(t, http.MethodPost, "/equipos/"+id+"/baja", `{"confirmar":true}`, token); rec.Code != http.StatusOK {
		t.Fatalf("baja con equipos.dar_baja: estado = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}
	if rec := env.request(t, http.MethodPut, "/equipos/"+id, validEquipoJSON(), token); rec.Code != http.StatusForbidden {
		t.Fatalf("PUT con solo equipos.dar_baja: estado = %d; se esperaba 403", rec.Code)
	}
}

func TestEquiposListadoDetalleYMovimientos(t *testing.T) {
	env := newCoreTestEnv(t)
	token := env.signer.token(t, time.Now())
	env.authorizer.identity = identityWith("equipos.ver")

	var gotFilter EquipoListFilter
	env.equipos.listEquiposFn = func(_ context.Context, filter EquipoListFilter) (EquipoPage, error) {
		gotFilter = filter
		return EquipoPage{Equipos: []Equipo{{ID: testEquipoID, Nombre: "Laptop"}}, Total: 12, Pagina: 2, PorPagina: 5, TotalPaginas: 3}, nil
	}
	rec := env.request(t, http.MethodGet, "/equipos?q=laptop&estado=operativo&orden=nombre&direccion=desc&pagina=2&por_pagina=5&categoria_id=11111111-1111-4111-8111-111111111111", "", token)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /equipos: estado = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}
	if gotFilter.Search != "laptop" || gotFilter.Estado != EstadoOperativo || gotFilter.Sort != "nombre" || gotFilter.Direction != "desc" ||
		gotFilter.Page != 2 || gotFilter.PageSize != 5 || gotFilter.CategoriaID != "11111111-1111-4111-8111-111111111111" {
		t.Fatalf("filtro recibido = %+v", gotFilter)
	}
	for _, key := range []string{`"equipos"`, `"total":12`, `"pagina":2`, `"por_pagina":5`, `"total_paginas":3`} {
		if !strings.Contains(rec.Body.String(), key) {
			t.Fatalf("respuesta sin %s: %s", key, rec.Body.String())
		}
	}

	if rec := env.request(t, http.MethodGet, "/equipos?categoria_id=no-uuid", "", token); rec.Code != http.StatusBadRequest {
		t.Fatalf("filtro inválido: estado = %d; se esperaba 400", rec.Code)
	}
	if rec := env.request(t, http.MethodGet, "/equipos?orden=desconocido", "", token); rec.Code != http.StatusBadRequest {
		t.Fatalf("orden inválido: estado = %d; se esperaba 400", rec.Code)
	}

	env.equipos.getEquipoFn = func(_ context.Context, id string) (*Equipo, error) {
		if id != testEquipoID {
			t.Fatalf("id recibido = %q", id)
		}
		return &Equipo{ID: id, CodigoPatrimonial: "EQ-001", Nombre: "Laptop", Estado: EstadoOperativo}, nil
	}
	rec = env.request(t, http.MethodGet, "/equipos/"+testEquipoID, "", token)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"codigo_patrimonial":"EQ-001"`) {
		t.Fatalf("GET detalle: estado = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}

	var gotMovFilter MovimientoListFilter
	var gotMovEquipo string
	env.equipos.listMovimientosFn = func(_ context.Context, equipoID string, filter MovimientoListFilter) (MovimientoPage, error) {
		gotMovEquipo, gotMovFilter = equipoID, filter
		return MovimientoPage{Movimientos: []Movimiento{{ID: "mov-1", Tipo: "estado", ValorAnterior: "Operativo", ValorNuevo: "En reparación"}}, Total: 1, Pagina: 1, PorPagina: 10, TotalPaginas: 1}, nil
	}
	rec = env.request(t, http.MethodGet, "/equipos/"+testEquipoID+"/movimientos?tipo=estado&desde=2026-01-01&hasta=2026-01-31&pagina=1&por_pagina=10", "", token)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET movimientos: estado = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}
	if gotMovEquipo != testEquipoID || gotMovFilter.Tipo != "estado" || gotMovFilter.Desde != "2026-01-01" || gotMovFilter.Hasta != "2026-01-31" {
		t.Fatalf("filtro de movimientos = equipo %q, %+v", gotMovEquipo, gotMovFilter)
	}
	if !strings.Contains(rec.Body.String(), `"movimientos"`) || !strings.Contains(rec.Body.String(), `"valor_nuevo":"En reparación"`) {
		t.Fatalf("respuesta movimientos = %s", rec.Body.String())
	}
	if rec := env.request(t, http.MethodGet, "/equipos/"+testEquipoID+"/movimientos?tipo=otro", "", token); rec.Code != http.StatusBadRequest {
		t.Fatalf("tipo inválido: estado = %d; se esperaba 400", rec.Code)
	}

	env.equipos.getEquipoFn = func(context.Context, string) (*Equipo, error) {
		return nil, ErrEquipoNotFound
	}
	rec = env.request(t, http.MethodGet, "/equipos/"+testEquipoID, "", token)
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "El equipo no existe") {
		t.Fatalf("detalle inexistente: estado = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}
}

func TestEquiposCreacionYEdicionValidanJSONYUsanActor(t *testing.T) {
	env := newCoreTestEnv(t)
	token := env.signer.token(t, time.Now())
	env.authorizer.identity = identityWith("equipos.ver", "equipos.crear", "equipos.editar")

	var gotInput EquipoInput
	var gotActor string
	env.equipos.createEquipoFn = func(_ context.Context, input EquipoInput, actorSub string) (*Equipo, error) {
		gotInput, gotActor = input, actorSub
		return &Equipo{ID: testEquipoID, CodigoPatrimonial: input.CodigoPatrimonial, Nombre: input.Nombre, Estado: input.Estado, CreadoPorSub: actorSub}, nil
	}
	rec := env.request(t, http.MethodPost, "/equipos", validEquipoJSON(), token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST equipo: estado = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}
	if gotActor != coreTestSub || gotInput.CodigoPatrimonial != "EQ-0001" || gotInput.Nombre != "Laptop" ||
		gotInput.CategoriaID != "11111111-1111-4111-8111-111111111111" || gotInput.Estado != "operativo" ||
		gotInput.UbicacionID != "22222222-2222-4222-8222-222222222222" || gotInput.DepartamentoID != "33333333-3333-4333-8333-333333333333" ||
		gotInput.ResponsableID != "44444444-4444-4444-8444-444444444444" || gotInput.FechaAdquisicion != "2025-01-15" ||
		gotInput.Observaciones != "Equipo nuevo" {
		t.Fatalf("input recibido = %+v, actor = %q", gotInput, gotActor)
	}

	// JSON estricto: campo desconocido, dos objetos y JSON mal formado.
	for name, body := range map[string]string{
		"campo desconocido": strings.Replace(validEquipoJSON(), `"nombre": "Laptop",`, `"nombre": "Laptop", "extra": 1,`, 1),
		"dos objetos":       validEquipoJSON() + validEquipoJSON(),
		"json mal formado":  `{"codigo_patrimonial":`,
	} {
		if rec := env.request(t, http.MethodPost, "/equipos", body, token); rec.Code != http.StatusBadRequest {
			t.Fatalf("POST con %s: estado = %d; se esperaba 400", name, rec.Code)
		}
	}

	var gotID string
	env.equipos.updateEquipoFn = func(_ context.Context, id string, input EquipoInput, actorSub string) (*Equipo, error) {
		gotID, gotInput, gotActor = id, input, actorSub
		return &Equipo{ID: id, CodigoPatrimonial: input.CodigoPatrimonial, Nombre: input.Nombre, Estado: input.Estado, ActualizadoPorSub: actorSub}, nil
	}
	rec = env.request(t, http.MethodPut, "/equipos/"+testEquipoID, validEquipoJSON(), token)
	if rec.Code != http.StatusOK || gotID != testEquipoID || gotActor != coreTestSub || gotInput.Nombre != "Laptop" {
		t.Fatalf("PUT equipo: estado = %d, id = %q, actor = %q, input = %+v", rec.Code, gotID, gotActor, gotInput)
	}
}

func TestEquiposBajaYObservaciones(t *testing.T) {
	env := newCoreTestEnv(t)
	token := env.signer.token(t, time.Now())
	env.authorizer.identity = identityWith("equipos.ver", "equipos.editar", "equipos.dar_baja")

	bajaCalls := 0
	var gotActor string
	env.equipos.darDeBajaEquipoFn = func(_ context.Context, id, actorSub string) (*Equipo, error) {
		bajaCalls++
		gotActor = actorSub
		return &Equipo{ID: id, Estado: EstadoDadoDeBaja, ActualizadoPorSub: actorSub}, nil
	}

	for _, body := range []string{`{}`, `{"confirmar":false}`, `{"confirmar":"true"}`, `{"confirmar":true,"extra":1}`} {
		rec := env.request(t, http.MethodPost, "/equipos/"+testEquipoID+"/baja", body, token)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("baja con %s: estado = %d; se esperaba 400", body, rec.Code)
		}
	}
	if bajaCalls != 0 {
		t.Fatalf("el servicio de baja no debía llamarse sin confirmación (llamadas=%d)", bajaCalls)
	}

	rec := env.request(t, http.MethodPost, "/equipos/"+testEquipoID+"/baja", `{"confirmar":true}`, token)
	if rec.Code != http.StatusOK || bajaCalls != 1 || gotActor != coreTestSub || !strings.Contains(rec.Body.String(), `"estado":"dado_de_baja"`) {
		t.Fatalf("baja confirmada: estado = %d, llamadas = %d, actor = %q, cuerpo = %s", rec.Code, bajaCalls, gotActor, rec.Body.String())
	}

	var gotObs, gotObsID string
	env.equipos.agregarObservacionFn = func(_ context.Context, id, observacion, actorSub string) (*Movimiento, error) {
		gotObsID, gotObs, gotActor = id, observacion, actorSub
		return &Movimiento{ID: "mov-1", EquipoID: id, Tipo: "observacion", Observaciones: observacion, UsuarioSub: actorSub}, nil
	}
	rec = env.request(t, http.MethodPost, "/equipos/"+testEquipoID+"/observaciones", `{"observaciones":"Se realizó limpieza"}`, token)
	if rec.Code != http.StatusCreated || gotObsID != testEquipoID || gotObs != "Se realizó limpieza" || gotActor != coreTestSub {
		t.Fatalf("observación: estado = %d, id = %q, obs = %q, actor = %q, cuerpo = %s", rec.Code, gotObsID, gotObs, gotActor, rec.Body.String())
	}
	if rec := env.request(t, http.MethodPost, "/equipos/"+testEquipoID+"/observaciones", `{"observaciones":"nota","extra":1}`, token); rec.Code != http.StatusBadRequest {
		t.Fatalf("observación con campo desconocido: estado = %d; se esperaba 400", rec.Code)
	}
}

func TestEquiposTraducenErroresDeNegocio(t *testing.T) {
	env := newCoreTestEnv(t)
	token := env.signer.token(t, time.Now())
	env.authorizer.identity = identityWith("equipos.ver", "equipos.crear", "equipos.editar", "equipos.dar_baja")

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		setup      func()
		wantStatus int
		wantText   string
	}{
		{
			name:   "validación",
			method: http.MethodPost,
			path:   "/equipos",
			body:   validEquipoJSON(),
			setup: func() {
				env.equipos.createEquipoFn = func(context.Context, EquipoInput, string) (*Equipo, error) {
					return nil, invalid("El campo «nombre» es obligatorio")
				}
			},
			wantStatus: http.StatusBadRequest,
			wantText:   "El campo «nombre» es obligatorio",
		},
		{
			name:   "código duplicado",
			method: http.MethodPost,
			path:   "/equipos",
			body:   validEquipoJSON(),
			setup: func() {
				env.equipos.createEquipoFn = func(context.Context, EquipoInput, string) (*Equipo, error) {
					return nil, ErrEquipoExists
				}
			},
			wantStatus: http.StatusConflict,
			wantText:   "ya existe un equipo con ese código patrimonial",
		},
		{
			name:   "catálogo inactivo",
			method: http.MethodPost,
			path:   "/equipos",
			body:   validEquipoJSON(),
			setup: func() {
				env.equipos.createEquipoFn = func(context.Context, EquipoInput, string) (*Equipo, error) {
					return nil, ErrCategoriaInactiva
				}
			},
			wantStatus: http.StatusBadRequest,
			wantText:   "está inactiva",
		},
		{
			name:   "responsable de otro departamento",
			method: http.MethodPost,
			path:   "/equipos",
			body:   validEquipoJSON(),
			setup: func() {
				env.equipos.createEquipoFn = func(context.Context, EquipoInput, string) (*Equipo, error) {
					return nil, ErrResponsableDepartamento
				}
			},
			wantStatus: http.StatusBadRequest,
			wantText:   "no pertenece al departamento indicado",
		},
		{
			name:   "equipo inexistente",
			method: http.MethodGet,
			path:   "/equipos/" + testEquipoID,
			setup: func() {
				env.equipos.getEquipoFn = func(context.Context, string) (*Equipo, error) {
					return nil, ErrEquipoNotFound
				}
			},
			wantStatus: http.StatusNotFound,
			wantText:   "El equipo no existe",
		},
		{
			name:   "edición de equipo dado de baja",
			method: http.MethodPut,
			path:   "/equipos/" + testEquipoID,
			body:   validEquipoJSON(),
			setup: func() {
				env.equipos.updateEquipoFn = func(context.Context, string, EquipoInput, string) (*Equipo, error) {
					return nil, ErrEquipoDadoDeBaja
				}
			},
			wantStatus: http.StatusConflict,
			wantText:   "dado de baja",
		},
		{
			name:   "baja repetida",
			method: http.MethodPost,
			path:   "/equipos/" + testEquipoID + "/baja",
			body:   `{"confirmar":true}`,
			setup: func() {
				env.equipos.darDeBajaEquipoFn = func(context.Context, string, string) (*Equipo, error) {
					return nil, ErrEquipoYaDadoDeBaja
				}
			},
			wantStatus: http.StatusConflict,
			wantText:   "ya está dado de baja",
		},
		{
			name:   "observación en equipo dado de baja",
			method: http.MethodPost,
			path:   "/equipos/" + testEquipoID + "/observaciones",
			body:   `{"observaciones":"nota"}`,
			setup: func() {
				env.equipos.agregarObservacionFn = func(context.Context, string, string, string) (*Movimiento, error) {
					return nil, ErrEquipoDadoDeBaja
				}
			},
			wantStatus: http.StatusConflict,
			wantText:   "dado de baja",
		},
		{
			name:   "error interno sin detalles",
			method: http.MethodGet,
			path:   "/equipos",
			setup: func() {
				env.equipos.listEquiposFn = func(context.Context, EquipoListFilter) (EquipoPage, error) {
					return EquipoPage{}, errors.New("detalle interno sensible")
				}
			},
			wantStatus: http.StatusInternalServerError,
			wantText:   "Error interno del servidor",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.setup()
			rec := env.request(t, tc.method, tc.path, tc.body, token)
			if rec.Code != tc.wantStatus {
				t.Fatalf("estado = %d; se esperaba %d (cuerpo: %s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tc.wantText) {
				t.Fatalf("cuerpo = %s; se esperaba %q", rec.Body.String(), tc.wantText)
			}
			if strings.Contains(rec.Body.String(), "detalle interno sensible") {
				t.Fatal("la respuesta no debe filtrar errores internos")
			}
		})
	}
}
