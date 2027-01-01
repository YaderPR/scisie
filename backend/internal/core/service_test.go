package core

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeCatalogRepo struct {
	listCategoriasFn     func(ctx context.Context) ([]Categoria, error)
	createCategoriaFn    func(ctx context.Context, nombre, descripcion string) (*Categoria, error)
	updateCategoriaFn    func(ctx context.Context, id, nombre, descripcion string, activo bool) (*Categoria, error)
	listUbicacionesFn    func(ctx context.Context) ([]Ubicacion, error)
	createUbicacionFn    func(ctx context.Context, input UbicacionInput) (*Ubicacion, error)
	updateUbicacionFn    func(ctx context.Context, id string, input UbicacionInput, activo bool) (*Ubicacion, error)
	listDepartamentosFn  func(ctx context.Context) ([]Departamento, error)
	createDepartamentoFn func(ctx context.Context, nombre, descripcion string) (*Departamento, error)
	updateDepartamentoFn func(ctx context.Context, id, nombre, descripcion string, activo bool) (*Departamento, error)
	listResponsablesFn   func(ctx context.Context) ([]Responsable, error)
	createResponsableFn  func(ctx context.Context, input ResponsableInput) (*Responsable, error)
	updateResponsableFn  func(ctx context.Context, id string, input ResponsableInput, activo bool) (*Responsable, error)
	getDashboardFn       func(ctx context.Context) (*DashboardResumen, error)
}

func (f *fakeCatalogRepo) getDashboard(ctx context.Context) (*DashboardResumen, error) {
	if f.getDashboardFn != nil {
		return f.getDashboardFn(ctx)
	}
	return &DashboardResumen{}, nil
}

func (f *fakeCatalogRepo) listCategorias(ctx context.Context) ([]Categoria, error) {
	if f.listCategoriasFn != nil {
		return f.listCategoriasFn(ctx)
	}
	return nil, nil
}

func (f *fakeCatalogRepo) createCategoria(ctx context.Context, nombre, descripcion string) (*Categoria, error) {
	if f.createCategoriaFn != nil {
		return f.createCategoriaFn(ctx, nombre, descripcion)
	}
	return &Categoria{Nombre: nombre, Descripcion: descripcion, Activo: true}, nil
}

func (f *fakeCatalogRepo) updateCategoria(ctx context.Context, id, nombre, descripcion string, activo bool) (*Categoria, error) {
	if f.updateCategoriaFn != nil {
		return f.updateCategoriaFn(ctx, id, nombre, descripcion, activo)
	}
	return &Categoria{ID: id, Nombre: nombre, Descripcion: descripcion, Activo: activo}, nil
}

func (f *fakeCatalogRepo) listUbicaciones(ctx context.Context) ([]Ubicacion, error) {
	if f.listUbicacionesFn != nil {
		return f.listUbicacionesFn(ctx)
	}
	return nil, nil
}

func (f *fakeCatalogRepo) createUbicacion(ctx context.Context, input UbicacionInput) (*Ubicacion, error) {
	if f.createUbicacionFn != nil {
		return f.createUbicacionFn(ctx, input)
	}
	return &Ubicacion{Nombre: input.Nombre, Edificio: input.Edificio, Piso: input.Piso, Descripcion: input.Descripcion, Activo: true}, nil
}

func (f *fakeCatalogRepo) updateUbicacion(ctx context.Context, id string, input UbicacionInput, activo bool) (*Ubicacion, error) {
	if f.updateUbicacionFn != nil {
		return f.updateUbicacionFn(ctx, id, input, activo)
	}
	return &Ubicacion{ID: id, Nombre: input.Nombre, Edificio: input.Edificio, Piso: input.Piso, Descripcion: input.Descripcion, Activo: activo}, nil
}

func (f *fakeCatalogRepo) listDepartamentos(ctx context.Context) ([]Departamento, error) {
	if f.listDepartamentosFn != nil {
		return f.listDepartamentosFn(ctx)
	}
	return nil, nil
}

func (f *fakeCatalogRepo) createDepartamento(ctx context.Context, nombre, descripcion string) (*Departamento, error) {
	if f.createDepartamentoFn != nil {
		return f.createDepartamentoFn(ctx, nombre, descripcion)
	}
	return &Departamento{Nombre: nombre, Descripcion: descripcion, Activo: true}, nil
}

func (f *fakeCatalogRepo) updateDepartamento(ctx context.Context, id, nombre, descripcion string, activo bool) (*Departamento, error) {
	if f.updateDepartamentoFn != nil {
		return f.updateDepartamentoFn(ctx, id, nombre, descripcion, activo)
	}
	return &Departamento{ID: id, Nombre: nombre, Descripcion: descripcion, Activo: activo}, nil
}

func (f *fakeCatalogRepo) listResponsables(ctx context.Context) ([]Responsable, error) {
	if f.listResponsablesFn != nil {
		return f.listResponsablesFn(ctx)
	}
	return nil, nil
}

func (f *fakeCatalogRepo) createResponsable(ctx context.Context, input ResponsableInput) (*Responsable, error) {
	if f.createResponsableFn != nil {
		return f.createResponsableFn(ctx, input)
	}
	return &Responsable{NombreCompleto: input.NombreCompleto, Cargo: input.Cargo, DepartamentoID: input.DepartamentoID, Activo: true}, nil
}

func (f *fakeCatalogRepo) updateResponsable(ctx context.Context, id string, input ResponsableInput, activo bool) (*Responsable, error) {
	if f.updateResponsableFn != nil {
		return f.updateResponsableFn(ctx, id, input, activo)
	}
	return &Responsable{ID: id, NombreCompleto: input.NombreCompleto, Cargo: input.Cargo, DepartamentoID: input.DepartamentoID, Activo: activo}, nil
}

func TestValidateCamposObligatoriosYLongitudes(t *testing.T) {
	tests := []struct {
		name    string
		input   CategoriaInput
		wantErr bool
	}{
		{name: "válido", input: CategoriaInput{Nombre: "  Laptop  ", Descripcion: "  Equipos portátiles "}},
		{name: "nombre vacío", input: CategoriaInput{Nombre: "   "}, wantErr: true},
		{name: "nombre demasiado largo", input: CategoriaInput{Nombre: strings.Repeat("a", maxNombre+1)}, wantErr: true},
		{name: "descripción demasiado larga", input: CategoriaInput{Nombre: "Laptop", Descripcion: strings.Repeat("d", maxDescripcion+1)}, wantErr: true},
		{name: "caracteres de control", input: CategoriaInput{Nombre: "Lap\ntop"}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := validateCategoria(tc.input)
			if tc.wantErr {
				var validationErr *ValidationError
				if !errors.As(err, &validationErr) {
					t.Fatalf("error = %v; se esperaba ValidationError", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if got.Nombre != "Laptop" || got.Descripcion != "Equipos portátiles" {
				t.Fatalf("valores normalizados = %+v", got)
			}
		})
	}
}

func TestValidateUbicacionYDepartamento(t *testing.T) {
	if _, err := validateUbicacion(UbicacionInput{Nombre: "Sala 1"}); err == nil {
		t.Fatal("la ubicación sin edificio debía fallar")
	}
	ubicacion, err := validateUbicacion(UbicacionInput{Nombre: "  Sala 1 ", Edificio: " Edificio A ", Piso: " 2 ", Descripcion: " Laboratorio "})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if ubicacion.Nombre != "Sala 1" || ubicacion.Edificio != "Edificio A" || ubicacion.Piso != "2" || ubicacion.Descripcion != "Laboratorio" {
		t.Fatalf("ubicación normalizada = %+v", ubicacion)
	}
	if got, err := validateUbicacion(UbicacionInput{Nombre: "Sala 1", Edificio: "A"}); err != nil || got.Piso != "" || got.Descripcion != "" {
		t.Fatalf("opcionales vacíos = %+v, err = %v", got, err)
	}
	if _, err := validateDepartamento(DepartamentoInput{Nombre: ""}); err == nil {
		t.Fatal("el departamento sin nombre debía fallar")
	}
	if got, err := validateDepartamento(DepartamentoInput{Nombre: " Sistemas ", Descripcion: " TI "}); err != nil || got.Nombre != "Sistemas" || got.Descripcion != "TI" {
		t.Fatalf("departamento normalizado = %+v, err = %v", got, err)
	}
}

func TestValidateResponsable(t *testing.T) {
	const deptID = "11111111-1111-4111-8111-111111111111"

	if _, err := validateResponsable(ResponsableInput{NombreCompleto: "Ana", Cargo: "Técnica", DepartamentoID: "no-uuid"}); err == nil {
		t.Fatal("un departamento inválido debía fallar")
	}
	if _, err := validateResponsable(ResponsableInput{NombreCompleto: "Ana", DepartamentoID: deptID}); err == nil {
		t.Fatal("el cargo vacío debía fallar")
	}
	got, err := validateResponsable(ResponsableInput{
		NombreCompleto: "  Ana Pérez  ",
		Cargo:          " Técnica de redes ",
		DepartamentoID: " 11111111-1111-4111-8111-111111111111 ",
	})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if got.NombreCompleto != "Ana Pérez" || got.Cargo != "Técnica de redes" || got.DepartamentoID != deptID {
		t.Fatalf("responsable normalizado = %+v", got)
	}
}

func TestServiceListadosNoDevuelvenNil(t *testing.T) {
	service := newServiceWithRepository(&fakeCatalogRepo{}, nil)
	ctx := context.Background()

	categorias, err := service.ListCategorias(ctx)
	if err != nil || categorias == nil || len(categorias) != 0 {
		t.Fatalf("categorías = %#v, err = %v", categorias, err)
	}
	ubicaciones, err := service.ListUbicaciones(ctx)
	if err != nil || ubicaciones == nil || len(ubicaciones) != 0 {
		t.Fatalf("ubicaciones = %#v, err = %v", ubicaciones, err)
	}
	departamentos, err := service.ListDepartamentos(ctx)
	if err != nil || departamentos == nil || len(departamentos) != 0 {
		t.Fatalf("departamentos = %#v, err = %v", departamentos, err)
	}
	responsables, err := service.ListResponsables(ctx)
	if err != nil || responsables == nil || len(responsables) != 0 {
		t.Fatalf("responsables = %#v, err = %v", responsables, err)
	}
}

func TestServiceCreaYActualizaCategoriasNormalizadas(t *testing.T) {
	var gotNombre, gotDescripcion string
	service := newServiceWithRepository(&fakeCatalogRepo{
		createCategoriaFn: func(_ context.Context, nombre, descripcion string) (*Categoria, error) {
			gotNombre, gotDescripcion = nombre, descripcion
			return &Categoria{ID: "id", Nombre: nombre, Descripcion: descripcion, Activo: true}, nil
		},
	}, nil)

	if _, err := service.CreateCategoria(context.Background(), CategoriaInput{Nombre: "  Monitor ", Descripcion: " Pantallas "}); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if gotNombre != "Monitor" || gotDescripcion != "Pantallas" {
		t.Fatalf("valores enviados al repositorio = %q/%q", gotNombre, gotDescripcion)
	}
}

func TestServiceValidacionNoLlamaAlRepositorio(t *testing.T) {
	called := false
	service := newServiceWithRepository(&fakeCatalogRepo{
		createCategoriaFn: func(context.Context, string, string) (*Categoria, error) {
			called = true
			return nil, nil
		},
	}, nil)
	if _, err := service.CreateCategoria(context.Background(), CategoriaInput{Nombre: " "}); err == nil {
		t.Fatal("se esperaba error de validación")
	}
	if called {
		t.Fatal("el repositorio no debía ser llamado con entrada inválida")
	}
}

func TestServiceUpdateValidaIDYNormaliza(t *testing.T) {
	const id = "11111111-1111-4111-8111-111111111111"
	var gotID string
	var gotActivo bool
	var gotInput UbicacionInput
	service := newServiceWithRepository(&fakeCatalogRepo{
		updateUbicacionFn: func(_ context.Context, id string, input UbicacionInput, activo bool) (*Ubicacion, error) {
			gotID, gotInput, gotActivo = id, input, activo
			return &Ubicacion{ID: id, Nombre: input.Nombre, Edificio: input.Edificio, Activo: activo}, nil
		},
	}, nil)

	if _, err := service.UpdateUbicacion(context.Background(), "no-es-uuid", UbicacionInput{Nombre: "Sala", Edificio: "A"}, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("id inválido: error = %v; se esperaba ErrNotFound", err)
	}
	if _, err := service.UpdateUbicacion(context.Background(), id, UbicacionInput{Nombre: "Sala"}, true); err == nil {
		t.Fatal("ubicación sin edificio debía fallar")
	}
	if _, err := service.UpdateUbicacion(context.Background(), "  11111111-1111-4111-8111-111111111111 ", UbicacionInput{Nombre: " Sala ", Edificio: " Edificio A "}, false); err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if gotID != id || gotActivo || gotInput.Nombre != "Sala" || gotInput.Edificio != "Edificio A" {
		t.Fatalf("update recibido = id %q activo %v input %+v", gotID, gotActivo, gotInput)
	}
}

func TestServicePropagaErroresDeNegocio(t *testing.T) {
	ctx := context.Background()
	const deptID = "11111111-1111-4111-8111-111111111111"

	service := newServiceWithRepository(&fakeCatalogRepo{
		createDepartamentoFn: func(context.Context, string, string) (*Departamento, error) {
			return nil, ErrDepartamentoExists
		},
		createResponsableFn: func(context.Context, ResponsableInput) (*Responsable, error) {
			return nil, ErrDepartamentoInactivo
		},
	}, nil)

	if _, err := service.CreateDepartamento(ctx, DepartamentoInput{Nombre: "TI"}); !errors.Is(err, ErrDepartamentoExists) {
		t.Fatalf("error = %v; se esperaba ErrDepartamentoExists", err)
	}
	if _, err := service.CreateResponsable(ctx, ResponsableInput{NombreCompleto: "Ana", Cargo: "Técnica", DepartamentoID: deptID}); !errors.Is(err, ErrDepartamentoInactivo) {
		t.Fatalf("error = %v; se esperaba ErrDepartamentoInactivo", err)
	}
}
