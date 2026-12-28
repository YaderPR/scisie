package core

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"
)

// Implementaciones por defecto para que fakeCatalogRepo siga cumpliendo
// coreRepository en las pruebas de catálogos.
func (f *fakeCatalogRepo) listEquipos(context.Context, EquipoListFilter) ([]Equipo, int64, error) {
	return nil, 0, nil
}

func (f *fakeCatalogRepo) getEquipo(context.Context, string) (*Equipo, error) {
	return nil, ErrEquipoNotFound
}

func (f *fakeCatalogRepo) createEquipo(context.Context, EquipoInput, string) (*Equipo, error) {
	return nil, nil
}

func (f *fakeCatalogRepo) updateEquipo(context.Context, string, EquipoInput, string) (*Equipo, error) {
	return nil, ErrEquipoNotFound
}

func (f *fakeCatalogRepo) darDeBajaEquipo(context.Context, string, string) (*Equipo, error) {
	return nil, ErrEquipoNotFound
}

func (f *fakeCatalogRepo) agregarObservacion(context.Context, string, string, string) (*Movimiento, error) {
	return nil, ErrEquipoNotFound
}

func (f *fakeCatalogRepo) listMovimientos(context.Context, string, MovimientoListFilter) ([]Movimiento, int64, error) {
	return nil, 0, nil
}

type fakeEquipoRepo struct {
	fakeCatalogRepo
	listEquiposFn        func(ctx context.Context, filter EquipoListFilter) ([]Equipo, int64, error)
	getEquipoFn          func(ctx context.Context, id string) (*Equipo, error)
	createEquipoFn       func(ctx context.Context, input EquipoInput, actorSub string) (*Equipo, error)
	updateEquipoFn       func(ctx context.Context, id string, input EquipoInput, actorSub string) (*Equipo, error)
	darDeBajaEquipoFn    func(ctx context.Context, id, actorSub string) (*Equipo, error)
	agregarObservacionFn func(ctx context.Context, id, observacion, actorSub string) (*Movimiento, error)
	listMovimientosFn    func(ctx context.Context, equipoID string, filter MovimientoListFilter) ([]Movimiento, int64, error)
}

func (f *fakeEquipoRepo) listEquipos(ctx context.Context, filter EquipoListFilter) ([]Equipo, int64, error) {
	if f.listEquiposFn != nil {
		return f.listEquiposFn(ctx, filter)
	}
	return []Equipo{}, 0, nil
}

func (f *fakeEquipoRepo) getEquipo(ctx context.Context, id string) (*Equipo, error) {
	if f.getEquipoFn != nil {
		return f.getEquipoFn(ctx, id)
	}
	return &Equipo{ID: id, CodigoPatrimonial: "EQ-001", Nombre: "Equipo"}, nil
}

func (f *fakeEquipoRepo) createEquipo(ctx context.Context, input EquipoInput, actorSub string) (*Equipo, error) {
	if f.createEquipoFn != nil {
		return f.createEquipoFn(ctx, input, actorSub)
	}
	return &Equipo{ID: "equipo-1", CodigoPatrimonial: input.CodigoPatrimonial, Nombre: input.Nombre, Estado: input.Estado}, nil
}

func (f *fakeEquipoRepo) updateEquipo(ctx context.Context, id string, input EquipoInput, actorSub string) (*Equipo, error) {
	if f.updateEquipoFn != nil {
		return f.updateEquipoFn(ctx, id, input, actorSub)
	}
	return &Equipo{ID: id, CodigoPatrimonial: input.CodigoPatrimonial, Nombre: input.Nombre, Estado: input.Estado}, nil
}

func (f *fakeEquipoRepo) darDeBajaEquipo(ctx context.Context, id, actorSub string) (*Equipo, error) {
	if f.darDeBajaEquipoFn != nil {
		return f.darDeBajaEquipoFn(ctx, id, actorSub)
	}
	return &Equipo{ID: id, Estado: EstadoDadoDeBaja}, nil
}

func (f *fakeEquipoRepo) agregarObservacion(ctx context.Context, id, observacion, actorSub string) (*Movimiento, error) {
	if f.agregarObservacionFn != nil {
		return f.agregarObservacionFn(ctx, id, observacion, actorSub)
	}
	return &Movimiento{ID: "mov-1", EquipoID: id, Tipo: "observacion", Observaciones: observacion, UsuarioSub: actorSub}, nil
}

func (f *fakeEquipoRepo) listMovimientos(ctx context.Context, equipoID string, filter MovimientoListFilter) ([]Movimiento, int64, error) {
	if f.listMovimientosFn != nil {
		return f.listMovimientosFn(ctx, equipoID, filter)
	}
	return []Movimiento{}, 0, nil
}

func validEquipoInput() EquipoInput {
	return EquipoInput{
		CodigoPatrimonial:         "EQ-0001",
		Nombre:                    "Laptop de laboratorio",
		CategoriaID:               "11111111-1111-4111-8111-111111111111",
		Marca:                     "Dell",
		Modelo:                    "Latitude",
		Estado:                    EstadoOperativo,
		UbicacionID:               "22222222-2222-4222-8222-222222222222",
		DepartamentoID:            "33333333-3333-4333-8333-333333333333",
		ResponsableID:             "44444444-4444-4444-8444-444444444444",
		FechaAdquisicion:          "2025-01-15",
		FechaFinGarantia:          "2028-01-15",
		FechaProximoMantenimiento: "2026-06-01",
		Observaciones:             "Equipo nuevo",
	}
}

func TestValidateEquipoInputNormalizaYValida(t *testing.T) {
	input := validEquipoInput()
	input.CodigoPatrimonial = "  EQ-0001  "
	input.Nombre = "  Laptop de laboratorio  "
	input.CategoriaID = " 11111111-1111-4111-8111-111111111111 "
	input.UbicacionID = " 22222222-2222-4222-8222-222222222222 "
	input.DepartamentoID = " 33333333-3333-4333-8333-333333333333 "
	input.ResponsableID = " 44444444-4444-4444-8444-444444444444 "
	input.Marca = "  Dell "
	input.Estado = "  OPERATIVO "
	input.Observaciones = "  Equipo nuevo  "

	got, err := validateEquipoInput(input)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if got.CodigoPatrimonial != "EQ-0001" || got.Nombre != "Laptop de laboratorio" || got.Estado != EstadoOperativo ||
		got.CategoriaID != "11111111-1111-4111-8111-111111111111" || got.UbicacionID != "22222222-2222-4222-8222-222222222222" ||
		got.DepartamentoID != "33333333-3333-4333-8333-333333333333" || got.ResponsableID != "44444444-4444-4444-8444-444444444444" ||
		got.Marca != "Dell" || got.Observaciones != "Equipo nuevo" {
		t.Fatalf("input normalizado = %+v", got)
	}

	// Un responsable vacío es válido; las fechas y textos opcionales también.
	optional := validEquipoInput()
	optional.ResponsableID = "   "
	optional.Marca = ""
	optional.Modelo = ""
	optional.FechaAdquisicion = ""
	optional.FechaFinGarantia = ""
	optional.FechaProximoMantenimiento = ""
	optional.Observaciones = ""
	gotOptional, err := validateEquipoInput(optional)
	if err != nil {
		t.Fatalf("opcionales vacíos: %v", err)
	}
	if gotOptional.ResponsableID != "" || gotOptional.Marca != "" || gotOptional.FechaAdquisicion != "" || gotOptional.Observaciones != "" {
		t.Fatalf("opcionales normalizados = %+v", gotOptional)
	}

	tests := []struct {
		name      string
		mutate    func(*EquipoInput)
		wantError string
	}{
		{name: "código vacío", mutate: func(in *EquipoInput) { in.CodigoPatrimonial = "  " }, wantError: "código patrimonial"},
		{name: "nombre vacío", mutate: func(in *EquipoInput) { in.Nombre = "" }, wantError: "nombre"},
		{name: "categoría inválida", mutate: func(in *EquipoInput) { in.CategoriaID = "no-uuid" }, wantError: "categoría"},
		{name: "ubicación inválida", mutate: func(in *EquipoInput) { in.UbicacionID = "" }, wantError: "ubicación"},
		{name: "departamento inválido", mutate: func(in *EquipoInput) { in.DepartamentoID = "xyz" }, wantError: "departamento"},
		{name: "responsable inválido", mutate: func(in *EquipoInput) { in.ResponsableID = "xyz" }, wantError: "responsable"},
		{name: "estado desconocido", mutate: func(in *EquipoInput) { in.Estado = "roto" }, wantError: "estado"},
		{name: "estado dado de baja por edición genérica", mutate: func(in *EquipoInput) { in.Estado = EstadoDadoDeBaja }, wantError: "Dar de baja"},
		{name: "código demasiado largo", mutate: func(in *EquipoInput) { in.CodigoPatrimonial = strings.Repeat("a", maxCodigoPatrimonial+1) }, wantError: "código patrimonial"},
		{name: "nombre demasiado largo", mutate: func(in *EquipoInput) { in.Nombre = strings.Repeat("a", maxNombreEquipo+1) }, wantError: "nombre"},
		{name: "marca demasiado larga", mutate: func(in *EquipoInput) { in.Marca = strings.Repeat("a", maxMarca+1) }, wantError: "marca"},
		{name: "modelo demasiado largo", mutate: func(in *EquipoInput) { in.Modelo = strings.Repeat("a", maxModelo+1) }, wantError: "modelo"},
		{name: "observaciones demasiado largas", mutate: func(in *EquipoInput) { in.Observaciones = strings.Repeat("a", maxObservacionesEquipo+1) }, wantError: "observaciones"},
		{name: "fecha de adquisición inválida", mutate: func(in *EquipoInput) { in.FechaAdquisicion = "15/01/2025" }, wantError: "fecha de adquisición"},
		{name: "fecha de garantía inválida", mutate: func(in *EquipoInput) { in.FechaFinGarantia = "2025-02-30" }, wantError: "fecha de fin de garantía"},
		{name: "mantenimiento inválido", mutate: func(in *EquipoInput) { in.FechaProximoMantenimiento = "mañana" }, wantError: "fecha de próximo mantenimiento"},
		{name: "garantía anterior a adquisición", mutate: func(in *EquipoInput) { in.FechaFinGarantia = "2024-12-31" }, wantError: "no puede ser anterior"},
		{name: "caracteres de control", mutate: func(in *EquipoInput) { in.Nombre = "Lap\ntop" }, wantError: "caracteres no permitidos"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := validEquipoInput()
			tc.mutate(&input)
			if _, err := validateEquipoInput(input); err == nil {
				t.Fatal("se esperaba ValidationError")
			} else {
				var validationErr *ValidationError
				if !errors.As(err, &validationErr) {
					t.Fatalf("error = %v; se esperaba ValidationError", err)
				}
				if !strings.Contains(err.Error(), tc.wantError) {
					t.Fatalf("error = %q; se esperaba que contuviera %q", err.Error(), tc.wantError)
				}
			}
		})
	}

	// Fecha de garantía igual a la de adquisición es válida.
	equal := validEquipoInput()
	equal.FechaFinGarantia = equal.FechaAdquisicion
	if _, err := validateEquipoInput(equal); err != nil {
		t.Fatalf("garantía igual a adquisición debía ser válida: %v", err)
	}
}

func TestValidateObservacionEquipo(t *testing.T) {
	if _, err := validateObservacionEquipo("   "); err == nil || !strings.Contains(err.Error(), "obligatori") {
		t.Fatalf("observación vacía: error = %v", err)
	}
	if _, err := validateObservacionEquipo(strings.Repeat("a", maxObservacionMovimiento+1)); err == nil {
		t.Fatal("observación demasiado larga debía fallar")
	}
	if _, err := validateObservacionEquipo("Nota\ncon salto"); err == nil {
		t.Fatal("observación con carácter de control debía fallar")
	}
	got, err := validateObservacionEquipo("  Se realizó limpieza preventiva  ")
	if err != nil || got != "Se realizó limpieza preventiva" {
		t.Fatalf("observación normalizada = %q, err = %v", got, err)
	}
}

func TestParseEquipoListFilter(t *testing.T) {
	filter, err := parseEquipoListFilter(url.Values{})
	if err != nil {
		t.Fatalf("valores vacíos: %v", err)
	}
	if filter.Page != 1 || filter.PageSize != defaultEquipoPageSize || filter.Sort != "codigo_patrimonial" || filter.Direction != "asc" {
		t.Fatalf("filtro por defecto = %+v", filter)
	}

	values := url.Values{
		"q":               {"  laptop  "},
		"categoria_id":    {" 11111111-1111-4111-8111-111111111111 "},
		"ubicacion_id":    {"22222222-2222-4222-8222-222222222222"},
		"departamento_id": {"33333333-3333-4333-8333-333333333333"},
		"responsable_id":  {"44444444-4444-4444-8444-444444444444"},
		"estado":          {"EN_REPARACION"},
		"orden":           {"responsable"},
		"direccion":       {"DESC"},
		"pagina":          {"3"},
		"por_pagina":      {"25"},
	}
	filter, err = parseEquipoListFilter(values)
	if err != nil {
		t.Fatalf("valores válidos: %v", err)
	}
	if filter.Search != "laptop" || filter.CategoriaID != "11111111-1111-4111-8111-111111111111" ||
		filter.UbicacionID != "22222222-2222-4222-8222-222222222222" || filter.DepartamentoID != "33333333-3333-4333-8333-333333333333" ||
		filter.ResponsableID != "44444444-4444-4444-8444-444444444444" || filter.Estado != EstadoEnReparacion ||
		filter.Sort != "responsable" || filter.Direction != "desc" || filter.Page != 3 || filter.PageSize != 25 {
		t.Fatalf("filtro parseado = %+v", filter)
	}

	invalidCases := []struct {
		name  string
		query url.Values
	}{
		{"uuid de categoría", url.Values{"categoria_id": {"no-uuid"}}},
		{"uuid de ubicación", url.Values{"ubicacion_id": {"123"}}},
		{"uuid de departamento", url.Values{"departamento_id": {"abc"}}},
		{"uuid de responsable", url.Values{"responsable_id": {"xyz"}}},
		{"estado inválido", url.Values{"estado": {"roto"}}},
		{"orden inválido", url.Values{"orden": {"id; DROP TABLE core.equipos"}}},
		{"dirección inválida", url.Values{"direccion": {"sideways"}}},
		{"página cero", url.Values{"pagina": {"0"}}},
		{"página no numérica", url.Values{"pagina": {"abc"}}},
		{"tamaño cero", url.Values{"por_pagina": {"0"}}},
		{"tamaño excesivo", url.Values{"por_pagina": {"101"}}},
		{"búsqueda con control", url.Values{"q": {"lap\ntop"}}},
		{"búsqueda demasiado larga", url.Values{"q": {strings.Repeat("a", maxBusquedaEquipo+1)}}},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parseEquipoListFilter(tc.query); err == nil {
				t.Fatal("se esperaba ValidationError")
			} else {
				var validationErr *ValidationError
				if !errors.As(err, &validationErr) {
					t.Fatalf("error = %v; se esperaba ValidationError", err)
				}
			}
		})
	}
}

func TestParseMovimientoListFilter(t *testing.T) {
	filter, err := parseMovimientoListFilter(url.Values{})
	if err != nil {
		t.Fatalf("valores vacíos: %v", err)
	}
	if filter.Page != 1 || filter.PageSize != defaultEquipoPageSize || filter.Tipo != "" || filter.Desde != "" || filter.Hasta != "" {
		t.Fatalf("filtro por defecto = %+v", filter)
	}

	filter, err = parseMovimientoListFilter(url.Values{
		"tipo":       {"ESTADO"},
		"desde":      {"2026-01-01"},
		"hasta":      {"2026-01-31"},
		"pagina":     {"2"},
		"por_pagina": {"50"},
	})
	if err != nil {
		t.Fatalf("valores válidos: %v", err)
	}
	if filter.Tipo != "estado" || filter.Desde != "2026-01-01" || filter.Hasta != "2026-01-31" || filter.Page != 2 || filter.PageSize != 50 {
		t.Fatalf("filtro parseado = %+v", filter)
	}

	invalidCases := []struct {
		name  string
		query url.Values
	}{
		{"tipo inválido", url.Values{"tipo": {"otro"}}},
		{"desde inválida", url.Values{"desde": {"01/01/2026"}}},
		{"hasta inválida", url.Values{"hasta": {"2026-02-30"}}},
		{"rango invertido", url.Values{"desde": {"2026-02-01"}, "hasta": {"2026-01-01"}}},
		{"página inválida", url.Values{"pagina": {"-1"}}},
		{"tamaño excesivo", url.Values{"por_pagina": {"1000"}}},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parseMovimientoListFilter(tc.query); err == nil {
				t.Fatal("se esperaba ValidationError")
			}
		})
	}
}

func TestServiceEquiposDeleganYNormalizan(t *testing.T) {
	ctx := context.Background()
	const id = "11111111-1111-4111-8111-111111111111"
	const actor = "sub-actor"

	var gotFilter EquipoListFilter
	var gotMovFilter MovimientoListFilter
	var gotInput EquipoInput
	var gotActor, gotID, gotObs string
	repo := &fakeEquipoRepo{
		listEquiposFn: func(_ context.Context, filter EquipoListFilter) ([]Equipo, int64, error) {
			gotFilter = filter
			return []Equipo{{ID: id}}, 25, nil
		},
		getEquipoFn: func(_ context.Context, got string) (*Equipo, error) {
			gotID = got
			return &Equipo{ID: got}, nil
		},
		createEquipoFn: func(_ context.Context, input EquipoInput, actorSub string) (*Equipo, error) {
			gotInput, gotActor = input, actorSub
			return &Equipo{ID: id, CodigoPatrimonial: input.CodigoPatrimonial}, nil
		},
		updateEquipoFn: func(_ context.Context, got string, input EquipoInput, actorSub string) (*Equipo, error) {
			gotID, gotInput, gotActor = got, input, actorSub
			return &Equipo{ID: got, CodigoPatrimonial: input.CodigoPatrimonial}, nil
		},
		darDeBajaEquipoFn: func(_ context.Context, got, actorSub string) (*Equipo, error) {
			gotID, gotActor = got, actorSub
			return &Equipo{ID: got, Estado: EstadoDadoDeBaja}, nil
		},
		agregarObservacionFn: func(_ context.Context, got, observacion, actorSub string) (*Movimiento, error) {
			gotID, gotObs, gotActor = got, observacion, actorSub
			return &Movimiento{EquipoID: got, Tipo: "observacion", Observaciones: observacion}, nil
		},
		listMovimientosFn: func(_ context.Context, equipoID string, filter MovimientoListFilter) ([]Movimiento, int64, error) {
			gotID, gotMovFilter = equipoID, filter
			return []Movimiento{{ID: "mov-1", EquipoID: equipoID}}, 12, nil
		},
	}
	service := newServiceWithRepository(repo, nil)

	page, err := service.ListEquipos(ctx, EquipoListFilter{})
	if err != nil {
		t.Fatalf("ListEquipos: %v", err)
	}
	if gotFilter.Page != 1 || gotFilter.PageSize != defaultEquipoPageSize || page.Total != 25 || page.TotalPaginas != 3 || page.Pagina != 1 || page.PorPagina != defaultEquipoPageSize {
		t.Fatalf("página equipos = %+v, filtro = %+v", page, gotFilter)
	}

	if _, err := service.GetEquipo(ctx, "no-es-uuid"); !errors.Is(err, ErrEquipoNotFound) {
		t.Fatalf("id inválido: error = %v; se esperaba ErrEquipoNotFound", err)
	}
	if _, err := service.GetEquipo(ctx, "  "+id+"  "); err != nil || gotID != id {
		t.Fatalf("GetEquipo: gotID=%q err=%v", gotID, err)
	}

	input := validEquipoInput()
	input.CodigoPatrimonial = "  EQ-0002  "
	created, err := service.CreateEquipo(ctx, input, actor)
	if err != nil || created.CodigoPatrimonial != "EQ-0002" || gotInput.CodigoPatrimonial != "EQ-0002" || gotActor != actor {
		t.Fatalf("CreateEquipo: created=%+v input=%+v actor=%q err=%v", created, gotInput, gotActor, err)
	}

	if _, err := service.UpdateEquipo(ctx, "no-es-uuid", input, actor); !errors.Is(err, ErrEquipoNotFound) {
		t.Fatalf("UpdateEquipo id inválido: error = %v", err)
	}
	if _, err := service.UpdateEquipo(ctx, id, input, actor); err != nil || gotID != id || gotActor != actor {
		t.Fatalf("UpdateEquipo: gotID=%q actor=%q err=%v", gotID, gotActor, err)
	}

	if _, err := service.DarDeBajaEquipo(ctx, id, actor); err != nil || gotID != id || gotActor != actor {
		t.Fatalf("DarDeBajaEquipo: gotID=%q actor=%q err=%v", gotID, gotActor, err)
	}

	if _, err := service.AgregarObservacion(ctx, id, "  nota  ", actor); err != nil || gotID != id || gotObs != "nota" || gotActor != actor {
		t.Fatalf("AgregarObservacion: gotID=%q obs=%q actor=%q err=%v", gotID, gotObs, gotActor, err)
	}
	if _, err := service.AgregarObservacion(ctx, id, "   ", actor); err == nil {
		t.Fatal("observación vacía debía fallar")
	}

	movPage, err := service.ListMovimientos(ctx, id, MovimientoListFilter{})
	if err != nil {
		t.Fatalf("ListMovimientos: %v", err)
	}
	if gotID != id || gotMovFilter.Page != 1 || gotMovFilter.PageSize != defaultEquipoPageSize ||
		movPage.Total != 12 || movPage.TotalPaginas != 2 || len(movPage.Movimientos) != 1 {
		t.Fatalf("página movimientos = %+v, filtro = %+v", movPage, gotMovFilter)
	}
	if _, err := service.ListMovimientos(ctx, "no-es-uuid", MovimientoListFilter{}); !errors.Is(err, ErrEquipoNotFound) {
		t.Fatalf("ListMovimientos id inválido: error = %v", err)
	}
}

func TestServiceEquiposListadosVaciosNoSonNil(t *testing.T) {
	ctx := context.Background()
	const id = "11111111-1111-4111-8111-111111111111"
	repo := &fakeEquipoRepo{
		listEquiposFn: func(context.Context, EquipoListFilter) ([]Equipo, int64, error) {
			return nil, 0, nil
		},
		listMovimientosFn: func(context.Context, string, MovimientoListFilter) ([]Movimiento, int64, error) {
			return nil, 0, nil
		},
	}
	service := newServiceWithRepository(repo, nil)

	page, err := service.ListEquipos(ctx, EquipoListFilter{})
	if err != nil || page.Equipos == nil || len(page.Equipos) != 0 || page.TotalPaginas != 0 {
		t.Fatalf("página equipos vacía = %#v, err = %v", page, err)
	}
	movPage, err := service.ListMovimientos(ctx, id, MovimientoListFilter{})
	if err != nil || movPage.Movimientos == nil || len(movPage.Movimientos) != 0 || movPage.TotalPaginas != 0 {
		t.Fatalf("página movimientos vacía = %#v, err = %v", movPage, err)
	}
}

func TestServiceEquiposPropagaErroresDeNegocio(t *testing.T) {
	ctx := context.Background()
	const id = "11111111-1111-4111-8111-111111111111"
	repo := &fakeEquipoRepo{
		createEquipoFn: func(context.Context, EquipoInput, string) (*Equipo, error) {
			return nil, ErrEquipoExists
		},
		updateEquipoFn: func(context.Context, string, EquipoInput, string) (*Equipo, error) {
			return nil, ErrEquipoDadoDeBaja
		},
		darDeBajaEquipoFn: func(context.Context, string, string) (*Equipo, error) {
			return nil, ErrEquipoYaDadoDeBaja
		},
		agregarObservacionFn: func(context.Context, string, string, string) (*Movimiento, error) {
			return nil, ErrEquipoDadoDeBaja
		},
		listMovimientosFn: func(context.Context, string, MovimientoListFilter) ([]Movimiento, int64, error) {
			return nil, 0, ErrEquipoNotFound
		},
	}
	service := newServiceWithRepository(repo, nil)

	if _, err := service.CreateEquipo(ctx, validEquipoInput(), "actor"); !errors.Is(err, ErrEquipoExists) {
		t.Fatalf("CreateEquipo: error = %v", err)
	}
	if _, err := service.UpdateEquipo(ctx, id, validEquipoInput(), "actor"); !errors.Is(err, ErrEquipoDadoDeBaja) {
		t.Fatalf("UpdateEquipo: error = %v", err)
	}
	if _, err := service.DarDeBajaEquipo(ctx, id, "actor"); !errors.Is(err, ErrEquipoYaDadoDeBaja) {
		t.Fatalf("DarDeBajaEquipo: error = %v", err)
	}
	if _, err := service.AgregarObservacion(ctx, id, "nota", "actor"); !errors.Is(err, ErrEquipoDadoDeBaja) {
		t.Fatalf("AgregarObservacion: error = %v", err)
	}
	if _, err := service.ListMovimientos(ctx, id, MovimientoListFilter{}); !errors.Is(err, ErrEquipoNotFound) {
		t.Fatalf("ListMovimientos: error = %v", err)
	}
}
