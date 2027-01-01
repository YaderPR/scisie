package core

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

// CatalogService expone las operaciones de catálogos que consumen los
// handlers; se define como interfaz para probarlos con dobles.
type CatalogService interface {
	ListCategorias(ctx context.Context) ([]Categoria, error)
	CreateCategoria(ctx context.Context, input CategoriaInput) (*Categoria, error)
	UpdateCategoria(ctx context.Context, id string, input CategoriaInput, activo bool) (*Categoria, error)

	ListUbicaciones(ctx context.Context) ([]Ubicacion, error)
	CreateUbicacion(ctx context.Context, input UbicacionInput) (*Ubicacion, error)
	UpdateUbicacion(ctx context.Context, id string, input UbicacionInput, activo bool) (*Ubicacion, error)

	ListDepartamentos(ctx context.Context) ([]Departamento, error)
	CreateDepartamento(ctx context.Context, input DepartamentoInput) (*Departamento, error)
	UpdateDepartamento(ctx context.Context, id string, input DepartamentoInput, activo bool) (*Departamento, error)

	ListResponsables(ctx context.Context) ([]Responsable, error)
	CreateResponsable(ctx context.Context, input ResponsableInput) (*Responsable, error)
	UpdateResponsable(ctx context.Context, id string, input ResponsableInput, activo bool) (*Responsable, error)
}

// catalogRepository es el subconjunto del repositorio que usa el servicio.
type catalogRepository interface {
	listCategorias(ctx context.Context) ([]Categoria, error)
	createCategoria(ctx context.Context, nombre, descripcion string) (*Categoria, error)
	updateCategoria(ctx context.Context, id, nombre, descripcion string, activo bool) (*Categoria, error)

	listUbicaciones(ctx context.Context) ([]Ubicacion, error)
	createUbicacion(ctx context.Context, input UbicacionInput) (*Ubicacion, error)
	updateUbicacion(ctx context.Context, id string, input UbicacionInput, activo bool) (*Ubicacion, error)

	listDepartamentos(ctx context.Context) ([]Departamento, error)
	createDepartamento(ctx context.Context, nombre, descripcion string) (*Departamento, error)
	updateDepartamento(ctx context.Context, id, nombre, descripcion string, activo bool) (*Departamento, error)

	listResponsables(ctx context.Context) ([]Responsable, error)
	createResponsable(ctx context.Context, input ResponsableInput) (*Responsable, error)
	updateResponsable(ctx context.Context, id string, input ResponsableInput, activo bool) (*Responsable, error)
}

// coreRepository agrupa las operaciones de persistencia de catálogos y
// equipos que necesita el servicio de core-api.
type coreRepository interface {
	catalogRepository
	equipoRepository
	dashboardRepository
}

// Service implementa las reglas de negocio de catálogos y equipos del
// inventario.
type Service struct {
	repo   coreRepository
	logger *slog.Logger
}

// NewService construye el servicio de core-api con el pool de PostgreSQL.
func NewService(pool *pgxpool.Pool, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{repo: newRepository(pool), logger: logger}
}

func newServiceWithRepository(repo coreRepository, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{repo: repo, logger: logger}
}

func normalizePathID(raw string) (string, error) {
	id, ok := normalizeUUID(raw)
	if !ok {
		return "", ErrNotFound
	}
	return id, nil
}

// --- Categorías ---

func (s *Service) ListCategorias(ctx context.Context) ([]Categoria, error) {
	items, err := s.repo.listCategorias(ctx)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []Categoria{}
	}
	return items, nil
}

func (s *Service) CreateCategoria(ctx context.Context, input CategoriaInput) (*Categoria, error) {
	normalized, err := validateCategoria(input)
	if err != nil {
		return nil, err
	}
	return s.repo.createCategoria(ctx, normalized.Nombre, normalized.Descripcion)
}

func (s *Service) UpdateCategoria(ctx context.Context, id string, input CategoriaInput, activo bool) (*Categoria, error) {
	normalizedID, err := normalizePathID(id)
	if err != nil {
		return nil, err
	}
	normalized, err := validateCategoria(input)
	if err != nil {
		return nil, err
	}
	return s.repo.updateCategoria(ctx, normalizedID, normalized.Nombre, normalized.Descripcion, activo)
}

// --- Ubicaciones ---

func (s *Service) ListUbicaciones(ctx context.Context) ([]Ubicacion, error) {
	items, err := s.repo.listUbicaciones(ctx)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []Ubicacion{}
	}
	return items, nil
}

func (s *Service) CreateUbicacion(ctx context.Context, input UbicacionInput) (*Ubicacion, error) {
	normalized, err := validateUbicacion(input)
	if err != nil {
		return nil, err
	}
	return s.repo.createUbicacion(ctx, normalized)
}

func (s *Service) UpdateUbicacion(ctx context.Context, id string, input UbicacionInput, activo bool) (*Ubicacion, error) {
	normalizedID, err := normalizePathID(id)
	if err != nil {
		return nil, err
	}
	normalized, err := validateUbicacion(input)
	if err != nil {
		return nil, err
	}
	return s.repo.updateUbicacion(ctx, normalizedID, normalized, activo)
}

// --- Departamentos ---

func (s *Service) ListDepartamentos(ctx context.Context) ([]Departamento, error) {
	items, err := s.repo.listDepartamentos(ctx)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []Departamento{}
	}
	return items, nil
}

func (s *Service) CreateDepartamento(ctx context.Context, input DepartamentoInput) (*Departamento, error) {
	normalized, err := validateDepartamento(input)
	if err != nil {
		return nil, err
	}
	return s.repo.createDepartamento(ctx, normalized.Nombre, normalized.Descripcion)
}

func (s *Service) UpdateDepartamento(ctx context.Context, id string, input DepartamentoInput, activo bool) (*Departamento, error) {
	normalizedID, err := normalizePathID(id)
	if err != nil {
		return nil, err
	}
	normalized, err := validateDepartamento(input)
	if err != nil {
		return nil, err
	}
	return s.repo.updateDepartamento(ctx, normalizedID, normalized.Nombre, normalized.Descripcion, activo)
}

// --- Responsables ---

func (s *Service) ListResponsables(ctx context.Context) ([]Responsable, error) {
	items, err := s.repo.listResponsables(ctx)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []Responsable{}
	}
	return items, nil
}

func (s *Service) CreateResponsable(ctx context.Context, input ResponsableInput) (*Responsable, error) {
	normalized, err := validateResponsable(input)
	if err != nil {
		return nil, err
	}
	return s.repo.createResponsable(ctx, normalized)
}

func (s *Service) UpdateResponsable(ctx context.Context, id string, input ResponsableInput, activo bool) (*Responsable, error) {
	normalizedID, err := normalizePathID(id)
	if err != nil {
		return nil, err
	}
	normalized, err := validateResponsable(input)
	if err != nil {
		return nil, err
	}
	return s.repo.updateResponsable(ctx, normalizedID, normalized, activo)
}
