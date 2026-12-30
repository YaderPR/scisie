package core

import (
	"context"
)

// EquiposService expone las operaciones de inventario e historial que
// consumen los handlers de core-api (RF-06 a RF-11, RF-16 a RF-19).
type EquiposService interface {
	ListEquipos(ctx context.Context, filter EquipoListFilter) (EquipoPage, error)
	GetEquipo(ctx context.Context, id string) (*Equipo, error)
	CreateEquipo(ctx context.Context, input EquipoInput, actorSub string) (*Equipo, error)
	UpdateEquipo(ctx context.Context, id string, input EquipoInput, actorSub string) (*Equipo, error)
	DarDeBajaEquipo(ctx context.Context, id, actorSub string) (*Equipo, error)
	AgregarObservacion(ctx context.Context, id, observacion, actorSub string) (*Movimiento, error)
	ListMovimientos(ctx context.Context, equipoID string, filter MovimientoListFilter) (MovimientoPage, error)
}

func normalizeEquipoListFilter(filter EquipoListFilter) EquipoListFilter {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 {
		filter.PageSize = defaultEquipoPageSize
	}
	if filter.PageSize > maxEquipoPageSize {
		filter.PageSize = maxEquipoPageSize
	}
	if filter.Sort == "" {
		filter.Sort = "codigo_patrimonial"
	}
	if filter.Direction == "" {
		filter.Direction = "asc"
	}
	return filter
}

func normalizeMovimientoListFilter(filter MovimientoListFilter) MovimientoListFilter {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 {
		filter.PageSize = defaultEquipoPageSize
	}
	if filter.PageSize > maxEquipoPageSize {
		filter.PageSize = maxEquipoPageSize
	}
	return filter
}

func totalPaginas(total int64, pageSize int) int {
	if total <= 0 || pageSize <= 0 {
		return 0
	}
	return int((total + int64(pageSize) - 1) / int64(pageSize))
}

func (s *Service) ListEquipos(ctx context.Context, filter EquipoListFilter) (EquipoPage, error) {
	filter = normalizeEquipoListFilter(filter)
	items, total, err := s.repo.listEquipos(ctx, filter)
	if err != nil {
		return EquipoPage{}, err
	}
	if items == nil {
		items = []Equipo{}
	}
	return EquipoPage{
		Equipos:      items,
		Total:        total,
		Pagina:       filter.Page,
		PorPagina:    filter.PageSize,
		TotalPaginas: totalPaginas(total, filter.PageSize),
	}, nil
}

func (s *Service) GetEquipo(ctx context.Context, id string) (*Equipo, error) {
	normalizedID, err := normalizePathID(id)
	if err != nil {
		return nil, ErrEquipoNotFound
	}
	return s.repo.getEquipo(ctx, normalizedID)
}

func (s *Service) CreateEquipo(ctx context.Context, input EquipoInput, actorSub string) (*Equipo, error) {
	normalized, err := validateEquipoInput(input)
	if err != nil {
		return nil, err
	}
	return s.repo.createEquipo(ctx, normalized, actorSub)
}

func (s *Service) UpdateEquipo(ctx context.Context, id string, input EquipoInput, actorSub string) (*Equipo, error) {
	normalizedID, err := normalizePathID(id)
	if err != nil {
		return nil, ErrEquipoNotFound
	}
	normalized, err := validateEquipoInput(input)
	if err != nil {
		return nil, err
	}
	return s.repo.updateEquipo(ctx, normalizedID, normalized, actorSub)
}

func (s *Service) DarDeBajaEquipo(ctx context.Context, id, actorSub string) (*Equipo, error) {
	normalizedID, err := normalizePathID(id)
	if err != nil {
		return nil, ErrEquipoNotFound
	}
	return s.repo.darDeBajaEquipo(ctx, normalizedID, actorSub)
}

func (s *Service) AgregarObservacion(ctx context.Context, id, observacion, actorSub string) (*Movimiento, error) {
	normalizedID, err := normalizePathID(id)
	if err != nil {
		return nil, ErrEquipoNotFound
	}
	normalized, err := validateObservacionEquipo(observacion)
	if err != nil {
		return nil, err
	}
	return s.repo.agregarObservacion(ctx, normalizedID, normalized, actorSub)
}

func (s *Service) ListMovimientos(ctx context.Context, equipoID string, filter MovimientoListFilter) (MovimientoPage, error) {
	normalizedID, err := normalizePathID(equipoID)
	if err != nil {
		return MovimientoPage{}, ErrEquipoNotFound
	}
	filter = normalizeMovimientoListFilter(filter)
	items, total, err := s.repo.listMovimientos(ctx, normalizedID, filter)
	if err != nil {
		return MovimientoPage{}, err
	}
	if items == nil {
		items = []Movimiento{}
	}
	return MovimientoPage{
		Movimientos:  items,
		Total:        total,
		Pagina:       filter.Page,
		PorPagina:    filter.PageSize,
		TotalPaginas: totalPaginas(total, filter.PageSize),
	}, nil
}
