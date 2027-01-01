package core

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	platformauthz "scisie/backend/internal/platform/authz"
)

type fakeDashboardService struct {
	getDashboardFn func(ctx context.Context) (*DashboardResumen, error)
}

func (f *fakeDashboardService) GetDashboard(ctx context.Context) (*DashboardResumen, error) {
	if f.getDashboardFn != nil {
		return f.getDashboardFn(ctx)
	}
	return &DashboardResumen{
		Indicadores: DashboardIndicadores{Total: 3, Operativo: 1, EnReparacion: 1, EnAlmacen: 1},
		PorEstado: []DashboardItem{
			{Clave: EstadoOperativo, Nombre: "Operativo", Cantidad: 1},
			{Clave: EstadoEnReparacion, Nombre: "En reparación", Cantidad: 1},
			{Clave: EstadoEnAlmacen, Nombre: "En almacén", Cantidad: 1},
			{Clave: EstadoDadoDeBaja, Nombre: "Dado de baja", Cantidad: 0},
		},
		PorCategoria: []DashboardItem{{Clave: "cat-1", Nombre: "Laptops", Cantidad: 3}},
		PorUbicacion: []DashboardItem{{Clave: "ubi-1", Nombre: "Laboratorio", Detalle: "Edificio A", Cantidad: 3}},
		UltimosMovimientos: []DashboardMovimiento{{
			ID: "mov-1", EquipoID: testEquipoID, EquipoCodigo: "EQ-001", EquipoNombre: "Laptop",
			Tipo: "estado", ValorAnterior: "Operativo", ValorNuevo: "En reparación",
			UsuarioSub: "sub-1", CreadoEn: time.Now(),
		}},
		AltasRecientes: []DashboardEquipo{{
			ID: testEquipoID, CodigoPatrimonial: "EQ-001", Nombre: "Laptop",
			Estado: EstadoOperativo, CategoriaNombre: "Laptops",
			UbicacionNombre: "Laboratorio", UbicacionEdificio: "Edificio A", CreadoEn: time.Now(),
		}},
	}, nil
}

func TestDashboardExigeJWTYPermisos(t *testing.T) {
	env := newCoreTestEnv(t)
	token := env.signer.token(t, time.Now())

	rec := env.request(t, http.MethodGet, "/dashboard/resumen", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("sin token: estado = %d; se esperaba 401", rec.Code)
	}
	if env.authorizer.calls != 0 {
		t.Fatal("no se debía consultar authz-service sin token")
	}

	env.authorizer.identity = identityWith("equipos.ver")
	if rec := env.request(t, http.MethodGet, "/dashboard/resumen", "", token); rec.Code != http.StatusForbidden {
		t.Fatalf("sin dashboard.ver: estado = %d; se esperaba 403", rec.Code)
	}

	env.authorizer.identity = identityWith("dashboard.ver")
	env.authorizer.err = platformauthz.ErrInactive
	if rec := env.request(t, http.MethodGet, "/dashboard/resumen", "", token); rec.Code != http.StatusForbidden {
		t.Fatalf("usuario inactivo: estado = %d; se esperaba 403", rec.Code)
	}

	env.authorizer.err = platformauthz.ErrUnavailable
	if rec := env.request(t, http.MethodGet, "/dashboard/resumen", "", token); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("authz caído: estado = %d; se esperaba 503", rec.Code)
	}
}

func TestDashboardDevuelveResumenJSON(t *testing.T) {
	env := newCoreTestEnv(t)
	env.authorizer.identity = identityWith("dashboard.ver")
	token := env.signer.token(t, time.Now())

	rec := env.request(t, http.MethodGet, "/dashboard/resumen", "", token)
	if rec.Code != http.StatusOK {
		t.Fatalf("estado = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("respuesta no es JSON: %v", err)
	}
	for _, key := range []string{"indicadores", "por_estado", "por_categoria", "por_ubicacion", "ultimos_movimientos", "altas_recientes"} {
		if _, ok := body[key]; !ok {
			t.Fatalf("falta la clave %q en %s", key, rec.Body.String())
		}
	}
	if !strings.Contains(rec.Body.String(), `"equipo_id":"`+testEquipoID+`"`) {
		t.Fatalf("la actividad reciente debe incluir equipo_id: %s", rec.Body.String())
	}
}

func TestDashboardErrorInternoNoFiltraDetalles(t *testing.T) {
	env := newCoreTestEnv(t)
	env.authorizer.identity = identityWith("dashboard.ver")
	env.dashboard.getDashboardFn = func(context.Context) (*DashboardResumen, error) {
		return nil, errors.New("fallo detallado de postgres")
	}
	token := env.signer.token(t, time.Now())

	rec := env.request(t, http.MethodGet, "/dashboard/resumen", "", token)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("estado = %d; se esperaba 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "postgres") {
		t.Fatalf("no debe filtrar el error interno: %s", rec.Body.String())
	}
}

func TestDashboardInventarioVacioDevuelveListasNoNulas(t *testing.T) {
	ctx := context.Background()
	service := newServiceWithRepository(&fakeCatalogRepo{
		getDashboardFn: func(context.Context) (*DashboardResumen, error) {
			return &DashboardResumen{}, nil
		},
	}, nil)

	resumen, err := service.GetDashboard(ctx)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	raw, err := json.Marshal(resumen)
	if err != nil {
		t.Fatalf("no se pudo serializar: %v", err)
	}
	if strings.Contains(string(raw), "null") {
		t.Fatalf("las listas vacías deben ser arreglos, no null: %s", raw)
	}
	if resumen.Indicadores.Total != 0 {
		t.Fatalf("total = %d; se esperaba 0", resumen.Indicadores.Total)
	}
}

func TestDashboardPropagaErrorDelRepositorio(t *testing.T) {
	ctx := context.Background()
	wantErr := errors.New("conexión perdida")
	service := newServiceWithRepository(&fakeCatalogRepo{
		getDashboardFn: func(context.Context) (*DashboardResumen, error) {
			return nil, wantErr
		},
	}, nil)

	if _, err := service.GetDashboard(ctx); !errors.Is(err, wantErr) {
		t.Fatalf("error = %v; se esperaba %v", err, wantErr)
	}
}
