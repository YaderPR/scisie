package core

import "context"

// DashboardService expone el resumen del panel que consumen los handlers de
// core-api (RF-26 a RF-30).
type DashboardService interface {
	GetDashboard(ctx context.Context) (*DashboardResumen, error)
}

// GetDashboard devuelve los indicadores, distribuciones y actividad reciente.
// Normaliza las listas a arreglos vacíos para que el JSON nunca contenga null
// cuando el inventario no tiene datos (CU-14, flujo alternativo).
func (s *Service) GetDashboard(ctx context.Context) (*DashboardResumen, error) {
	resumen, err := s.repo.getDashboard(ctx)
	if err != nil {
		return nil, err
	}
	if resumen == nil {
		resumen = &DashboardResumen{}
	}
	if resumen.PorEstado == nil {
		resumen.PorEstado = []DashboardItem{}
	}
	if resumen.PorCategoria == nil {
		resumen.PorCategoria = []DashboardItem{}
	}
	if resumen.PorUbicacion == nil {
		resumen.PorUbicacion = []DashboardItem{}
	}
	if resumen.UltimosMovimientos == nil {
		resumen.UltimosMovimientos = []DashboardMovimiento{}
	}
	if resumen.AltasRecientes == nil {
		resumen.AltasRecientes = []DashboardEquipo{}
	}
	return resumen, nil
}
