package communications

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	platformauthz "scisie/backend/internal/platform/authz"
	"scisie/backend/internal/platform/uuid"
)

// authzDirectory abstrae el directorio interno de authz-service. En
// producción lo implementa HTTPAuthzClient; en pruebas, un doble en memoria.
type AuthzDirectory interface {
	ListActiveUsers(ctx context.Context) ([]DirectorioUsuario, error)
	ListActiveUsersByRole(ctx context.Context, role string) ([]DirectorioUsuario, error)
	GetUser(ctx context.Context, sub string) (*DirectorioUsuario, error)
	ListRoles(ctx context.Context) ([]DirectorioRol, error)
}

// coreEquipos abstrae la consulta interna de equipos de core-api.
type CoreEquipos interface {
	GetEquipo(ctx context.Context, id string) (*EquipoResumen, error)
}

// store es la persistencia que necesita el servicio. Permite probar reglas de
// negocio sin PostgreSQL.
type Store interface {
	listNotificaciones(ctx context.Context, sub string, filter NotificacionFilter) ([]Notificacion, int, int, error)
	countUnreadNotifications(ctx context.Context, sub string) (int, error)
	setNotificationRead(ctx context.Context, sub, id string, read bool) (*Notificacion, error)

	getPreferencias(ctx context.Context, sub string) (Preferencias, error)
	upsertPreferencias(ctx context.Context, sub string, prefs Preferencias) (Preferencias, error)
	emailEnabled(ctx context.Context, sub, column string) (bool, error)

	listPlantillas(ctx context.Context) ([]PlantillaCorreo, error)
	getPlantilla(ctx context.Context, clave string) (*PlantillaCorreo, error)
	updatePlantilla(ctx context.Context, clave string, input PlantillaCorreoInput, actorSub string) (*PlantillaCorreo, error)

	publishComunicado(ctx context.Context, params comunicadoInsert) (*ComunicadoResult, error)
	listComunicados(ctx context.Context, page, pageSize int) (ComunicadoPage, error)
	listEntregas(ctx context.Context, page, pageSize int) (EntregaPage, error)
	processAlertEvent(ctx context.Context, params alertInsert) (int, int, bool, error)

	createHilo(ctx context.Context, params createHiloParams) error
	addMessage(ctx context.Context, params addMessageParams) (time.Time, error)
	hiloAccess(ctx context.Context, hiloID, sub string) (string, string, error)
	listHilos(ctx context.Context, params hiloListParams) (BandejaPage, int, error)
	countUnreadMessages(ctx context.Context, sub string) (int, error)
	getHilo(ctx context.Context, hiloID, sub string, markRead bool) (*HiloDetalle, error)
}

// Service implementa las reglas de negocio de notificaciones, comunicados,
// alertas y mensajería interna (RF-41 a RF-48).
type Service struct {
	repo       Store
	directory  AuthzDirectory
	equipos    CoreEquipos
	appBaseURL string
	logger     *slog.Logger
}

// NewService construye el servicio con sus dependencias reales.
func NewService(repo Store, directory AuthzDirectory, equipos CoreEquipos, appBaseURL string, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		repo:       repo,
		directory:  directory,
		equipos:    equipos,
		appBaseURL: strings.TrimRight(appBaseURL, "/"),
		logger:     logger,
	}
}

// --- Notificaciones (RF-41) ---

func (s *Service) ListNotificaciones(ctx context.Context, sub string, filter NotificacionFilter) (NotificacionPage, error) {
	normalized, err := normalizeNotificacionFilter(filter)
	if err != nil {
		return NotificacionPage{}, err
	}
	items, total, unread, err := s.repo.listNotificaciones(ctx, sub, normalized)
	if err != nil {
		return NotificacionPage{}, err
	}
	return NotificacionPage{
		Notificaciones: items,
		Total:          total,
		Pagina:         normalized.Page,
		PorPagina:      normalized.PageSize,
		TotalPaginas:   totalPages(total, normalized.PageSize),
		NoLeidas:       unread,
	}, nil
}

func (s *Service) UnreadNotifications(ctx context.Context, sub string) (int, error) {
	return s.repo.countUnreadNotifications(ctx, sub)
}

func (s *Service) SetNotificationRead(ctx context.Context, sub, id string, read bool) (*Notificacion, error) {
	normalized, ok := normalizeUUID(id)
	if !ok {
		return nil, ErrNotFound
	}
	return s.repo.setNotificationRead(ctx, sub, normalized, read)
}

// ListDirectoryUsers expone el directorio de usuarios activos a cualquier
// usuario autenticado para elegir destinatario de un mensaje.
func (s *Service) ListDirectoryUsers(ctx context.Context) ([]DirectorioUsuario, error) {
	users, err := s.directory.ListActiveUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: no se pudo consultar el directorio", ErrUpstream)
	}
	out := make([]DirectorioUsuario, 0, len(users))
	for _, user := range users {
		out = append(out, DirectorioUsuario{Sub: user.Sub, Nombre: user.Nombre, Email: user.Email})
	}
	return out, nil
}

// ListDirectoryRoles expone los roles activos para selectores de destinatario.
func (s *Service) ListDirectoryRoles(ctx context.Context) ([]DirectorioRol, error) {
	roles, err := s.directory.ListRoles(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: no se pudo consultar el directorio de roles", ErrUpstream)
	}
	if roles == nil {
		roles = []DirectorioRol{}
	}
	return roles, nil
}

// --- Preferencias (RF-48) ---

func (s *Service) GetPreferences(ctx context.Context, sub string) (Preferencias, error) {
	return s.repo.getPreferencias(ctx, sub)
}

func (s *Service) UpdatePreferences(ctx context.Context, sub string, input PreferenciasInput) (Preferencias, error) {
	if input.CorreoMensajes == nil && input.CorreoAlertas == nil && input.CorreoComunicados == nil {
		return Preferencias{}, invalid("Debes indicar al menos una preferencia")
	}
	current, err := s.repo.getPreferencias(ctx, sub)
	if err != nil {
		return Preferencias{}, err
	}
	if input.CorreoMensajes != nil {
		current.CorreoMensajes = *input.CorreoMensajes
	}
	if input.CorreoAlertas != nil {
		current.CorreoAlertas = *input.CorreoAlertas
	}
	if input.CorreoComunicados != nil {
		current.CorreoComunicados = *input.CorreoComunicados
	}
	return s.repo.upsertPreferencias(ctx, sub, current)
}

// --- Plantillas (RF-42) ---

func (s *Service) ListPlantillas(ctx context.Context) ([]PlantillaCorreo, error) {
	items, err := s.repo.listPlantillas(ctx)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []PlantillaCorreo{}
	}
	return items, nil
}

func (s *Service) UpdatePlantilla(ctx context.Context, clave string, input PlantillaCorreoInput, actorSub string) (*PlantillaCorreo, error) {
	clave = strings.TrimSpace(clave)
	if _, ok := templateVariables[clave]; !ok {
		return nil, ErrNotFound
	}
	validated, err := validatePlantillaInput(clave, input)
	if err != nil {
		return nil, err
	}
	return s.repo.updatePlantilla(ctx, clave, validated, actorSub)
}

// --- Comunicados (RF-44) ---

func (s *Service) PublishComunicado(ctx context.Context, input ComunicadoInput, actorSub string) (*ComunicadoResult, error) {
	validated, err := validateComunicadoInput(input)
	if err != nil {
		return nil, err
	}
	var recipients []DirectorioUsuario
	if validated.DestinatarioTipo == "rol" {
		recipients, err = s.directory.ListActiveUsersByRole(ctx, validated.RolID)
	} else {
		recipients, err = s.directory.ListActiveUsers(ctx)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: no se pudieron resolver los destinatarios", ErrUpstream)
	}
	if len(recipients) == 0 {
		return nil, ErrNoRecipients
	}

	comunicadoID := uuid.New()
	if comunicadoID == "" {
		return nil, errors.New("no se pudo generar el identificador del comunicado")
	}

	var emails []pendingEmail
	if validated.EnviarCorreo {
		plantilla, err := s.repo.getPlantilla(ctx, TipoComunicado)
		if err != nil {
			return nil, err
		}
		for _, recipient := range recipients {
			if !validCorreo(recipient.Email) {
				continue
			}
			enabled, err := s.repo.emailEnabled(ctx, recipient.Sub, "correo_comunicados")
			if err != nil {
				return nil, err
			}
			if !enabled {
				continue
			}
			subject, html, text, err := RenderEmail(*plantilla, map[string]string{
				"Titulo": validated.Titulo,
				"Cuerpo": validated.Cuerpo,
				"Enlace": s.appBaseURL + "/notificaciones",
			})
			if err != nil {
				s.logger.Warn("no se pudo renderizar la plantilla de comunicado", "error", err)
				continue
			}
			emails = append(emails, pendingEmail{
				ClaveIdempotencia: "comunicado:" + comunicadoID + ":" + recipient.Sub,
				PlantillaClave:    TipoComunicado,
				DestinatarioSub:   recipient.Sub,
				DestinatarioEmail: recipient.Email,
				Asunto:            subject,
				CuerpoHTML:        html,
				CuerpoTexto:       text,
			})
		}
	}

	return s.repo.publishComunicado(ctx, comunicadoInsert{
		ComunicadoID: comunicadoID,
		Input:        validated,
		ActorSub:     actorSub,
		Recipients:   recipients,
		Emails:       emails,
	})
}

func (s *Service) ListComunicados(ctx context.Context, page, pageSize int) (ComunicadoPage, error) {
	page, pageSize = normalizePage(page, pageSize)
	return s.repo.listComunicados(ctx, page, pageSize)
}

func (s *Service) ListEntregas(ctx context.Context, page, pageSize int) (EntregaPage, error) {
	page, pageSize = normalizePage(page, pageSize)
	return s.repo.listEntregas(ctx, page, pageSize)
}

// --- Alertas (RF-43, RNF-21) ---

// AlertTemplateKey traduce un asunto NATS a la plantilla y tipo de
// notificación asociados.
func AlertTemplateKey(subject string) (templateKey string, notifType string, ok bool) {
	switch subject {
	case "core.alerta.garantia_por_vencer":
		return TipoAlertaGarantia, TipoAlertaGarantia, true
	case "core.alerta.sin_movimiento":
		return TipoAlertaSinMovimiento, TipoAlertaSinMovimiento, true
	case "core.alerta.mantenimiento_programado":
		return TipoAlertaMantenimiento, TipoAlertaMantenimiento, true
	default:
		return "", "", false
	}
}

// ParseAlertEvent valida y convierte el payload JSON publicado por core-api.
func ParseAlertEvent(subject string, payload []byte) (AlertEvent, error) {
	if _, _, ok := AlertTemplateKey(subject); !ok {
		return AlertEvent{}, invalid("asunto de alerta desconocido: " + subject)
	}
	var body struct {
		EventID                   string `json:"event_id"`
		EquipoID                  string `json:"equipo_id"`
		CodigoPatrimonial         string `json:"codigo_patrimonial"`
		Nombre                    string `json:"nombre"`
		FechaEvaluacion           string `json:"fecha_evaluacion"`
		FechaFinGarantia          string `json:"fecha_fin_garantia"`
		FechaProximoMantenimiento string `json:"fecha_proximo_mantenimiento"`
		UltimoMovimientoEn        string `json:"ultimo_movimiento_en"`
		DiasRestantes             *int   `json:"dias_restantes"`
		DiasSinMovimiento         *int   `json:"dias_sin_movimiento"`
	}
	if err := json.Unmarshal(payload, &body); err != nil {
		return AlertEvent{}, invalid("payload de alerta inválido")
	}
	eventID, ok := normalizeUUID(body.EventID)
	if !ok {
		return AlertEvent{}, invalid("event_id de alerta inválido")
	}
	equipoID, ok := normalizeUUID(body.EquipoID)
	if !ok {
		return AlertEvent{}, invalid("equipo_id de alerta inválido")
	}
	codigo := strings.TrimSpace(body.CodigoPatrimonial)
	if codigo == "" {
		return AlertEvent{}, invalid("código patrimonial de alerta requerido")
	}
	event := AlertEvent{
		EventID:                   eventID,
		Subject:                   subject,
		EquipoID:                  equipoID,
		CodigoPatrimonial:         codigo,
		Nombre:                    strings.TrimSpace(body.Nombre),
		FechaEvaluacion:           strings.TrimSpace(body.FechaEvaluacion),
		FechaFinGarantia:          strings.TrimSpace(body.FechaFinGarantia),
		FechaProximoMantenimiento: strings.TrimSpace(body.FechaProximoMantenimiento),
		UltimoMovimientoEn:        strings.TrimSpace(body.UltimoMovimientoEn),
	}
	if body.DiasRestantes != nil {
		event.DiasRestantes = *body.DiasRestantes
	}
	if body.DiasSinMovimiento != nil {
		event.DiasSinMovimiento = *body.DiasSinMovimiento
	}
	switch subject {
	case "core.alerta.garantia_por_vencer":
		if event.FechaFinGarantia == "" {
			return AlertEvent{}, invalid("fecha_fin_garantia requerida")
		}
	case "core.alerta.mantenimiento_programado":
		if event.FechaProximoMantenimiento == "" {
			return AlertEvent{}, invalid("fecha_proximo_mantenimiento requerida")
		}
	}
	return event, nil
}

// AlertProcessResult resume el procesamiento de un evento de alerta.
type AlertProcessResult struct {
	Notificaciones int  `json:"notificaciones"`
	Correos        int  `json:"correos"`
	Duplicado      bool `json:"duplicado"`
}

// ProcessAlertEvent crea notificaciones y correos para los administradores
// activos. Si el evento ya fue procesado no repite nada (idempotencia).
func (s *Service) ProcessAlertEvent(ctx context.Context, event AlertEvent) (AlertProcessResult, error) {
	templateKey, notifType, ok := AlertTemplateKey(event.Subject)
	if !ok {
		return AlertProcessResult{}, invalid("asunto de alerta desconocido")
	}
	admins, err := s.directory.ListActiveUsersByRole(ctx, "administrador")
	if err != nil {
		return AlertProcessResult{}, fmt.Errorf("%w: no se pudieron resolver los administradores", ErrUpstream)
	}

	title, body := alertNotificationContent(notifType, event)
	plantilla, err := s.repo.getPlantilla(ctx, templateKey)
	if err != nil {
		return AlertProcessResult{}, err
	}
	link := s.appBaseURL + "/equipos/" + event.EquipoID
	subject, html, text, err := RenderEmail(*plantilla, map[string]string{
		"EquipoCodigo":              event.CodigoPatrimonial,
		"EquipoNombre":              event.Nombre,
		"FechaFinGarantia":          event.FechaFinGarantia,
		"FechaProximoMantenimiento": event.FechaProximoMantenimiento,
		"UltimoMovimiento":          ultimoMovimientoLabel(event.UltimoMovimientoEn),
		"DiasRestantes":             itoa(event.DiasRestantes),
		"DiasSinMovimiento":         itoa(event.DiasSinMovimiento),
		"Enlace":                    link,
	})
	if err != nil {
		return AlertProcessResult{}, fmt.Errorf("plantilla de alerta %s inválida: %w", templateKey, err)
	}

	var emails []pendingEmail
	for _, admin := range admins {
		if !validCorreo(admin.Email) {
			continue
		}
		enabled, err := s.repo.emailEnabled(ctx, admin.Sub, "correo_alertas")
		if err != nil {
			return AlertProcessResult{}, err
		}
		if !enabled {
			continue
		}
		emails = append(emails, pendingEmail{
			ClaveIdempotencia: "alerta:" + event.EventID + ":" + admin.Sub,
			PlantillaClave:    templateKey,
			DestinatarioSub:   admin.Sub,
			DestinatarioEmail: admin.Email,
			Asunto:            subject,
			CuerpoHTML:        html,
			CuerpoTexto:       text,
		})
	}

	notificaciones, correos, duplicate, err := s.repo.processAlertEvent(ctx, alertInsert{
		Event:       event,
		TemplateKey: templateKey,
		Titulo:      title,
		Cuerpo:      body,
		Recipients:  admins,
		Emails:      emails,
	})
	if err != nil {
		return AlertProcessResult{}, err
	}
	return AlertProcessResult{
		Notificaciones: notificaciones,
		Correos:        correos,
		Duplicado:      duplicate,
	}, nil
}

func alertNotificationContent(notifType string, event AlertEvent) (string, string) {
	equipo := event.CodigoPatrimonial
	if event.Nombre != "" {
		equipo += " — " + event.Nombre
	}
	switch notifType {
	case TipoAlertaGarantia:
		return "Garantía por vencer: " + event.CodigoPatrimonial,
			fmt.Sprintf("El equipo %s vence su garantía el %s (%d días restantes).", equipo, event.FechaFinGarantia, event.DiasRestantes)
	case TipoAlertaSinMovimiento:
		return "Equipo sin movimientos: " + event.CodigoPatrimonial,
			fmt.Sprintf("El equipo %s lleva %d días sin movimientos.", equipo, event.DiasSinMovimiento)
	case TipoAlertaMantenimiento:
		return "Mantenimiento programado: " + event.CodigoPatrimonial,
			fmt.Sprintf("El equipo %s tiene mantenimiento programado para el %s (%d días restantes).", equipo, event.FechaProximoMantenimiento, event.DiasRestantes)
	default:
		return "Alerta de inventario", "Se generó una alerta automática sobre un equipo."
	}
}

func ultimoMovimientoLabel(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return "Sin movimientos registrados"
	}
	return raw
}

// --- Mensajería (RF-45 a RF-48) ---

func (s *Service) CreateHilo(ctx context.Context, creator *platformauthz.Identity, input CrearHiloInput) (*CrearHiloResult, error) {
	if creator == nil || strings.TrimSpace(creator.Sub) == "" {
		return nil, invalid("No se pudo identificar al remitente")
	}
	validated, err := validateCrearHiloInput(input)
	if err != nil {
		return nil, err
	}
	if validated.DestinatarioSub == creator.Sub {
		return nil, ErrSelfRecipient
	}
	recipient, err := s.directory.GetUser(ctx, validated.DestinatarioSub)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, invalid("El destinatario seleccionado no existe")
		}
		return nil, fmt.Errorf("%w: no se pudo validar el destinatario", ErrUpstream)
	}
	if strings.ToLower(recipient.Estado) != "activo" {
		return nil, ErrRecipientInactive
	}

	var etiqueta string
	if validated.EquipoID != "" {
		equipo, err := s.equipos.GetEquipo(ctx, validated.EquipoID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				return nil, invalid("El equipo seleccionado no existe")
			}
			return nil, fmt.Errorf("%w: no se pudo validar el equipo", ErrUpstream)
		}
		if equipo.Estado == "dado_de_baja" {
			return nil, invalid("No se puede vincular un equipo dado de baja")
		}
		etiqueta = strings.TrimSpace(equipo.CodigoPatrimonial + " — " + equipo.Nombre)
	}

	hiloID := uuid.New()
	mensajeID := uuid.New()
	if hiloID == "" || mensajeID == "" {
		return nil, errors.New("no se pudo generar el identificador del hilo")
	}

	creatorName := strings.TrimSpace(creator.Nombre)
	if creatorName == "" {
		creatorName = "Un usuario"
	}
	tituloNotif := previewText("Nuevo mensaje de "+creatorName+": "+validated.Asunto, maxAsuntoLen)
	cuerpoNotif := previewText(validated.Cuerpo, 500)

	var email *pendingEmail
	if validCorreo(recipient.Email) {
		enabled, err := s.repo.emailEnabled(ctx, recipient.Sub, "correo_mensajes")
		if err != nil {
			return nil, err
		}
		if enabled {
			if plantilla, err := s.repo.getPlantilla(ctx, TipoMensajeNuevo); err == nil {
				subject, html, text, renderErr := RenderEmail(*plantilla, map[string]string{
					"Remitente": creatorName,
					"Asunto":    validated.Asunto,
					"Mensaje":   previewText(validated.Cuerpo, 1500),
					"Enlace":    s.appBaseURL + "/mensajes/" + hiloID,
				})
				if renderErr == nil {
					email = &pendingEmail{
						ClaveIdempotencia: "mensaje:" + mensajeID + ":" + recipient.Sub,
						PlantillaClave:    TipoMensajeNuevo,
						DestinatarioSub:   recipient.Sub,
						DestinatarioEmail: recipient.Email,
						Asunto:            subject,
						CuerpoHTML:        html,
						CuerpoTexto:       text,
					}
				} else if s.logger != nil {
					s.logger.Warn("no se pudo renderizar la plantilla de mensaje nuevo", "error", renderErr)
				}
			}
		}
	}

	if err := s.repo.createHilo(ctx, createHiloParams{
		HiloID:      hiloID,
		MensajeID:   mensajeID,
		CreadorSub:  creator.Sub,
		DestinoSub:  recipient.Sub,
		Asunto:      validated.Asunto,
		Cuerpo:      validated.Cuerpo,
		EquipoID:    validated.EquipoID,
		Etiqueta:    etiqueta,
		TituloNotif: tituloNotif,
		CuerpoNotif: cuerpoNotif,
		Email:       email,
	}); err != nil {
		return nil, err
	}
	return &CrearHiloResult{ID: hiloID, Asunto: validated.Asunto}, nil
}

func (s *Service) ListHilos(ctx context.Context, sub, folder string, page, pageSize int) (BandejaPage, error) {
	normalizedFolder, err := NormalizeFolder(folder)
	if err != nil {
		return BandejaPage{}, err
	}
	page, pageSize = normalizePage(page, pageSize)
	result, _, err := s.repo.listHilos(ctx, hiloListParams{
		Sub:      sub,
		Folder:   normalizedFolder,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return BandejaPage{}, err
	}
	subs := make([]string, 0, len(result.Hilos))
	for _, hilo := range result.Hilos {
		subs = append(subs, hilo.OtroUsuario.Sub)
	}
	users := s.resolveUsers(ctx, subs)
	for i := range result.Hilos {
		other := result.Hilos[i].OtroUsuario.Sub
		if user, ok := users[other]; ok {
			result.Hilos[i].OtroUsuario.Nombre = user.Nombre
			result.Hilos[i].OtroUsuario.Email = user.Email
			result.Hilos[i].OtroUsuario.Activo = strings.ToLower(user.Estado) == "activo"
		}
	}
	return result, nil
}

func (s *Service) GetHilo(ctx context.Context, sub, hiloID string) (*HiloDetalle, error) {
	normalized, ok := normalizeUUID(hiloID)
	if !ok {
		return nil, ErrNotFound
	}
	detail, err := s.repo.getHilo(ctx, normalized, sub, true)
	if err != nil {
		return nil, err
	}
	subs := make([]string, 0, len(detail.Participantes)+len(detail.Mensajes))
	for _, participant := range detail.Participantes {
		subs = append(subs, participant.Sub)
	}
	for _, message := range detail.Mensajes {
		subs = append(subs, message.AutorSub)
	}
	users := s.resolveUsers(ctx, subs)

	for i := range detail.Participantes {
		if user, ok := users[detail.Participantes[i].Sub]; ok {
			detail.Participantes[i].Nombre = user.Nombre
			detail.Participantes[i].Email = user.Email
			detail.Participantes[i].Activo = strings.ToLower(user.Estado) == "activo"
		}
	}
	if user, ok := users[detail.OtroUsuario.Sub]; ok {
		detail.OtroUsuario.Nombre = user.Nombre
		detail.OtroUsuario.Email = user.Email
		detail.OtroUsuario.Activo = strings.ToLower(user.Estado) == "activo"
	}
	for i := range detail.Mensajes {
		if user, ok := users[detail.Mensajes[i].AutorSub]; ok {
			detail.Mensajes[i].AutorNombre = user.Nombre
		}
	}
	return detail, nil
}

func (s *Service) ReplyHilo(ctx context.Context, author *platformauthz.Identity, hiloID string, input ResponderInput) (*Mensaje, error) {
	if author == nil || strings.TrimSpace(author.Sub) == "" {
		return nil, invalid("No se pudo identificar al remitente")
	}
	normalized, ok := normalizeUUID(hiloID)
	if !ok {
		return nil, ErrNotFound
	}
	validated, err := validateRespuestaInput(input)
	if err != nil {
		return nil, err
	}
	otherSub, asunto, err := s.repo.hiloAccess(ctx, normalized, author.Sub)
	if err != nil {
		return nil, err
	}
	users := s.resolveUsers(ctx, []string{author.Sub, otherSub})
	authorName := strings.TrimSpace(author.Nombre)
	if user, ok := users[author.Sub]; ok && strings.TrimSpace(user.Nombre) != "" {
		authorName = user.Nombre
	}
	if authorName == "" {
		authorName = "Un usuario"
	}

	tituloNotif := previewText("Nuevo mensaje de "+authorName+": "+asunto, maxAsuntoLen)
	cuerpoNotif := previewText(validated.Cuerpo, 500)

	var email *pendingEmail
	if other, ok := users[otherSub]; ok && validCorreo(other.Email) && strings.ToLower(other.Estado) == "activo" {
		enabled, err := s.repo.emailEnabled(ctx, otherSub, "correo_mensajes")
		if err != nil {
			return nil, err
		}
		if enabled {
			if plantilla, err := s.repo.getPlantilla(ctx, TipoMensajeNuevo); err == nil {
				subject, html, text, renderErr := RenderEmail(*plantilla, map[string]string{
					"Remitente": authorName,
					"Asunto":    asunto,
					"Mensaje":   previewText(validated.Cuerpo, 1500),
					"Enlace":    s.appBaseURL + "/mensajes/" + normalized,
				})
				if renderErr == nil {
					messageID := uuid.New()
					if messageID == "" {
						return nil, errors.New("no se pudo generar el identificador del mensaje")
					}
					email = &pendingEmail{
						ClaveIdempotencia: "mensaje:" + messageID + ":" + otherSub,
						PlantillaClave:    TipoMensajeNuevo,
						DestinatarioSub:   otherSub,
						DestinatarioEmail: other.Email,
						Asunto:            subject,
						CuerpoHTML:        html,
						CuerpoTexto:       text,
					}
					mensajeID := messageID
					createdAt, err := s.repo.addMessage(ctx, addMessageParams{
						MensajeID:   mensajeID,
						HiloID:      normalized,
						AutorSub:    author.Sub,
						DestinoSub:  otherSub,
						Cuerpo:      validated.Cuerpo,
						TituloNotif: tituloNotif,
						CuerpoNotif: cuerpoNotif,
						Email:       email,
					})
					if err != nil {
						return nil, err
					}
					return &Mensaje{
						ID:          mensajeID,
						HiloID:      normalized,
						AutorSub:    author.Sub,
						AutorNombre: authorName,
						Cuerpo:      validated.Cuerpo,
						CreadoEn:    createdAt,
					}, nil
				} else if s.logger != nil {
					s.logger.Warn("no se pudo renderizar la plantilla de mensaje nuevo", "error", renderErr)
				}
			}
		}
	}

	messageID := uuid.New()
	if messageID == "" {
		return nil, errors.New("no se pudo generar el identificador del mensaje")
	}
	createdAt, err := s.repo.addMessage(ctx, addMessageParams{
		MensajeID:   messageID,
		HiloID:      normalized,
		AutorSub:    author.Sub,
		DestinoSub:  otherSub,
		Cuerpo:      validated.Cuerpo,
		TituloNotif: tituloNotif,
		CuerpoNotif: cuerpoNotif,
	})
	if err != nil {
		return nil, err
	}
	return &Mensaje{
		ID:          messageID,
		HiloID:      normalized,
		AutorSub:    author.Sub,
		AutorNombre: authorName,
		Cuerpo:      validated.Cuerpo,
		CreadoEn:    createdAt,
	}, nil
}

func (s *Service) UnreadMessages(ctx context.Context, sub string) (int, error) {
	return s.repo.countUnreadMessages(ctx, sub)
}

// resolveUsers consulta los datos visibles de varios usuarios en authz. Si
// algún usuario ya no existe o authz falla puntualmente, se omite y la
// interfaz muestra el fallback sin romper la bandeja.
func (s *Service) resolveUsers(ctx context.Context, subs []string) map[string]DirectorioUsuario {
	out := make(map[string]DirectorioUsuario, len(subs))
	seen := make(map[string]struct{}, len(subs))
	for _, sub := range subs {
		if sub == "" {
			continue
		}
		if _, ok := seen[sub]; ok {
			continue
		}
		seen[sub] = struct{}{}
		user, err := s.directory.GetUser(ctx, sub)
		if err != nil || user == nil {
			continue
		}
		out[sub] = *user
	}
	return out
}
