package communications

import (
	"bytes"
	"errors"
	htmltemplate "html/template"
	"regexp"
	"strings"
	texttemplate "text/template"
	"text/template/parse"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100

	maxAsuntoLen    = 200
	maxCuerpoLen    = 5000
	maxPlantillaLen = 20000
	maxEmailLen     = 254
	maxNotificacion = 3000
)

// Errores de negocio del servicio de comunicaciones.
var (
	ErrNotFound          = errors.New("recurso no encontrado")
	ErrNoRecipients      = errors.New("no hay destinatarios activos")
	ErrRecipientInactive = errors.New("el destinatario no está activo")
	ErrSelfRecipient     = errors.New("no puedes enviarte un mensaje a ti mismo")
	ErrUpstream          = errors.New("servicio interno no disponible")
	ErrInvalidRule       = errors.New("regla de alerta desconocida")
)

// ValidationError representa una entrada inválida del cliente (HTTP 400).
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func invalid(message string) error { return &ValidationError{Message: message} }

// --- Notificaciones ---

const (
	TipoAlertaGarantia      = "alerta_garantia"
	TipoAlertaSinMovimiento = "alerta_sin_movimiento"
	TipoAlertaMantenimiento = "alerta_mantenimiento"
	TipoComunicado          = "comunicado"
	TipoMensajeNuevo        = "mensaje_nuevo"
	TipoSistema             = "sistema"
)

var notificationTypes = []string{
	TipoAlertaGarantia,
	TipoAlertaSinMovimiento,
	TipoAlertaMantenimiento,
	TipoComunicado,
	TipoMensajeNuevo,
	TipoSistema,
}

func isNotificationType(value string) bool {
	for _, item := range notificationTypes {
		if item == value {
			return true
		}
	}
	return false
}

// Notificacion es una entrada del centro de notificaciones del usuario.
type Notificacion struct {
	ID             string     `json:"id"`
	Tipo           string     `json:"tipo"`
	Titulo         string     `json:"titulo"`
	Cuerpo         string     `json:"cuerpo"`
	ReferenciaTipo string     `json:"referencia_tipo,omitempty"`
	ReferenciaID   string     `json:"referencia_id,omitempty"`
	Enlace         string     `json:"enlace,omitempty"`
	Leida          bool       `json:"leida"`
	LeidaEn        *time.Time `json:"leida_en,omitempty"`
	CreadoEn       time.Time  `json:"creado_en"`
}

// NotificationLink construye la ruta interna asociada a una notificación.
func NotificationLink(referenceType, referenceID string) string {
	if referenceID == "" {
		return ""
	}
	switch referenceType {
	case "equipo":
		return "/equipos/" + referenceID
	case "hilo":
		return "/mensajes/" + referenceID
	case "comunicado":
		return "/notificaciones"
	default:
		return ""
	}
}

// NotificacionFilter agrupa los filtros del listado paginado.
type NotificacionFilter struct {
	Page     int
	PageSize int
	Tipo     string
	Desde    string
	Hasta    string
}

// NotificacionPage es la respuesta paginada del centro de notificaciones.
type NotificacionPage struct {
	Notificaciones []Notificacion `json:"notificaciones"`
	Total          int            `json:"total"`
	Pagina         int            `json:"pagina"`
	PorPagina      int            `json:"por_pagina"`
	TotalPaginas   int            `json:"total_paginas"`
	NoLeidas       int            `json:"no_leidas"`
}

// --- Preferencias ---

// Preferencias agrupa los avisos por correo configurables por el usuario.
type Preferencias struct {
	CorreoMensajes    bool       `json:"correo_mensajes"`
	CorreoAlertas     bool       `json:"correo_alertas"`
	CorreoComunicados bool       `json:"correo_comunicados"`
	ActualizadoEn     *time.Time `json:"actualizado_en,omitempty"`
}

// PreferenciasInput contiene los valores editables por el usuario.
type PreferenciasInput struct {
	CorreoMensajes    *bool `json:"correo_mensajes"`
	CorreoAlertas     *bool `json:"correo_alertas"`
	CorreoComunicados *bool `json:"correo_comunicados"`
}

// DefaultPreferencias son los valores cuando el usuario nunca guardó fila.
func DefaultPreferencias() Preferencias {
	return Preferencias{
		CorreoMensajes:    true,
		CorreoAlertas:     true,
		CorreoComunicados: true,
	}
}

// --- Plantillas ---

// PlantillaCorreo es una plantilla editable por el administrador (RF-42).
type PlantillaCorreo struct {
	Clave             string    `json:"clave"`
	Nombre            string    `json:"nombre"`
	Asunto            string    `json:"asunto"`
	CuerpoHTML        string    `json:"cuerpo_html"`
	CuerpoTexto       string    `json:"cuerpo_texto"`
	Descripcion       string    `json:"descripcion"`
	ActualizadoPorSub string    `json:"actualizado_por_sub,omitempty"`
	ActualizadoEn     time.Time `json:"actualizado_en"`
}

// PlantillaCorreoInput contiene los campos editables de la plantilla.
type PlantillaCorreoInput struct {
	Asunto      string `json:"asunto"`
	CuerpoHTML  string `json:"cuerpo_html"`
	CuerpoTexto string `json:"cuerpo_texto"`
}

var templateVariables = map[string][]string{
	TipoAlertaGarantia:      {"EquipoCodigo", "EquipoNombre", "FechaFinGarantia", "DiasRestantes", "Enlace"},
	TipoAlertaSinMovimiento: {"EquipoCodigo", "EquipoNombre", "UltimoMovimiento", "DiasSinMovimiento", "Enlace"},
	TipoAlertaMantenimiento: {"EquipoCodigo", "EquipoNombre", "FechaProximoMantenimiento", "DiasRestantes", "Enlace"},
	TipoComunicado:          {"Titulo", "Cuerpo", "Enlace"},
	TipoMensajeNuevo:        {"Remitente", "Asunto", "Mensaje", "Enlace"},
}

// TemplateVariables devuelve una copia de las variables permitidas de una
// plantilla (para documentación y pruebas).
func TemplateVariables(clave string) []string {
	vars, ok := templateVariables[clave]
	if !ok {
		return nil
	}
	out := make([]string, len(vars))
	copy(out, vars)
	return out
}

func sampleTemplateData(clave string) map[string]string {
	data := map[string]string{}
	for _, name := range templateVariables[clave] {
		data[name] = "valor-de-prueba"
	}
	return data
}

func renderTemplate(kind, source, clave string, data map[string]string) (string, error) {
	switch kind {
	case "html":
		tpl, err := htmltemplate.New(clave).Option("missingkey=error").Parse(source)
		if err != nil {
			return "", err
		}
		if err := validateTemplateTree(tpl.Tree.Root); err != nil {
			return "", err
		}
		var buf bytes.Buffer
		if err := tpl.Execute(&buf, data); err != nil {
			return "", err
		}
		return buf.String(), nil
	case "text":
		tpl, err := texttemplate.New(clave).Option("missingkey=error").Parse(source)
		if err != nil {
			return "", err
		}
		if err := validateTemplateTree(tpl.Tree.Root); err != nil {
			return "", err
		}
		var buf bytes.Buffer
		if err := tpl.Execute(&buf, data); err != nil {
			return "", err
		}
		return buf.String(), nil
	default:
		return "", invalid("Tipo de plantilla desconocido")
	}
}

// validateTemplateTree restringe las plantillas a texto y variables simples
// ({{.Nombre}}). Rechaza funciones integradas, variables, tuberías y nodos de
// control para que el administrador no pueda ejecutar lógica arbitraria ni
// acceder a datos fuera del mapa permitido (RNF-19).
func validateTemplateTree(root *parse.ListNode) error {
	if root == nil {
		return nil
	}
	for _, node := range root.Nodes {
		switch n := node.(type) {
		case *parse.TextNode:
			continue
		case *parse.ActionNode:
			if n.Pipe == nil || len(n.Pipe.Decl) > 0 || len(n.Pipe.Cmds) != 1 {
				return invalidTemplateExpression()
			}
			cmd := n.Pipe.Cmds[0]
			if len(cmd.Args) != 1 {
				return invalidTemplateExpression()
			}
			switch cmd.Args[0].(type) {
			case *parse.FieldNode, *parse.StringNode, *parse.NumberNode:
				continue
			default:
				return invalidTemplateExpression()
			}
		default:
			return invalidTemplateExpression()
		}
	}
	return nil
}

func invalidTemplateExpression() error {
	return invalid("La plantilla solo admite variables simples como {{.Nombre}}; no se permiten funciones ni bloques de control")
}

func validatePlantillaInput(clave string, input PlantillaCorreoInput) (PlantillaCorreoInput, error) {
	vars, ok := templateVariables[clave]
	if !ok {
		return PlantillaCorreoInput{}, ErrNotFound
	}
	asunto := strings.TrimSpace(input.Asunto)
	html := strings.TrimSpace(input.CuerpoHTML)
	texto := strings.TrimSpace(input.CuerpoTexto)
	if asunto == "" {
		return PlantillaCorreoInput{}, invalid("El asunto de la plantilla es obligatorio")
	}
	if strings.ContainsAny(asunto, "\r\n") {
		return PlantillaCorreoInput{}, invalid("El asunto no puede contener saltos de línea")
	}
	if utf8.RuneCountInString(asunto) > maxAsuntoLen {
		return PlantillaCorreoInput{}, invalid("El asunto no puede superar 200 caracteres")
	}
	if html == "" || texto == "" {
		return PlantillaCorreoInput{}, invalid("El cuerpo HTML y el cuerpo de texto son obligatorios")
	}
	if utf8.RuneCountInString(html) > maxPlantillaLen || utf8.RuneCountInString(texto) > maxPlantillaLen {
		return PlantillaCorreoInput{}, invalid("El cuerpo de la plantilla no puede superar 20000 caracteres")
	}
	if nombre, ok := templateNames[clave]; ok && nombre == "" {
		return PlantillaCorreoInput{}, invalid("La plantilla no es válida")
	}
	sample := sampleTemplateData(clave)
	for _, item := range []struct {
		kind   string
		source string
		label  string
	}{
		{"text", asunto, "asunto"},
		{"html", html, "cuerpo HTML"},
		{"text", texto, "cuerpo de texto"},
	} {
		rendered, err := renderTemplate(item.kind, item.source, clave, sample)
		if err != nil {
			return PlantillaCorreoInput{}, invalid("La plantilla tiene sintaxis inválida en el " + item.label + ": " + templateErrorMessage(err, vars))
		}
		if item.kind == "text" && item.label == "asunto" && (strings.TrimSpace(rendered) == "" || strings.ContainsAny(rendered, "\r\n")) {
			return PlantillaCorreoInput{}, invalid("El asunto renderizado no puede quedar vacío ni contener saltos de línea")
		}
	}
	return PlantillaCorreoInput{Asunto: asunto, CuerpoHTML: html, CuerpoTexto: texto}, nil
}

var templateNames = map[string]string{
	TipoAlertaGarantia:      "Alerta de garantía",
	TipoAlertaSinMovimiento: "Alerta de sin movimiento",
	TipoAlertaMantenimiento: "Alerta de mantenimiento",
	TipoComunicado:          "Comunicado",
	TipoMensajeNuevo:        "Mensaje nuevo",
}

func templateErrorMessage(err error, vars []string) string {
	var validationErr *ValidationError
	if errors.As(err, &validationErr) {
		return validationErr.Message
	}
	message := err.Error()
	if strings.Contains(message, "map has no entry for key") {
		return "se usa una variable no permitida; variables disponibles: " + strings.Join(vars, ", ")
	}
	return "revise las etiquetas {{.Variable}}"
}

// RenderEmail renderiza asunto, HTML y texto plano de una plantilla con datos
// reales. Devuelve error si falta alguna variable o la sintaxis es inválida.
func RenderEmail(plantilla PlantillaCorreo, data map[string]string) (subject, html, text string, err error) {
	subject, err = renderTemplate("text", plantilla.Asunto, plantilla.Clave, data)
	if err != nil {
		return "", "", "", err
	}
	html, err = renderTemplate("html", plantilla.CuerpoHTML, plantilla.Clave, data)
	if err != nil {
		return "", "", "", err
	}
	text, err = renderTemplate("text", plantilla.CuerpoTexto, plantilla.Clave, data)
	if err != nil {
		return "", "", "", err
	}
	if strings.TrimSpace(subject) == "" || strings.ContainsAny(subject, "\r\n") {
		return "", "", "", invalid("El asunto renderizado no es válido")
	}
	return subject, html, text, nil
}

// --- Comunicados ---

// ComunicadoInput contiene los datos de publicación de un comunicado.
type ComunicadoInput struct {
	Titulo           string `json:"titulo"`
	Cuerpo           string `json:"cuerpo"`
	DestinatarioTipo string `json:"destinatario_tipo"`
	RolID            string `json:"rol_id"`
	EnviarCorreo     bool   `json:"enviar_correo"`
}

// ComunicadoResult es el resumen de la publicación.
type ComunicadoResult struct {
	ID               string    `json:"id"`
	Titulo           string    `json:"titulo"`
	DestinatarioTipo string    `json:"destinatario_tipo"`
	RolID            string    `json:"rol_id,omitempty"`
	EnviarCorreo     bool      `json:"enviar_correo"`
	Destinatarios    int       `json:"destinatarios"`
	CorreosEncolados int       `json:"correos_encolados"`
	CreadoEn         time.Time `json:"creado_en"`
}

// --- Mensajería ---

// DirectorioUsuario es la vista de un usuario devuelta por authz-service.
type DirectorioUsuario struct {
	Sub    string `json:"sub"`
	Nombre string `json:"nombre"`
	Email  string `json:"email"`
	Estado string `json:"estado,omitempty"`
}

// EquipoResumen es la vista mínima de un equipo para validar el vínculo.
type EquipoResumen struct {
	ID                string `json:"id"`
	CodigoPatrimonial string `json:"codigo_patrimonial"`
	Nombre            string `json:"nombre"`
	Estado            string `json:"estado"`
}

// Participante es uno de los dos usuarios de un hilo.
type Participante struct {
	Sub    string `json:"sub"`
	Nombre string `json:"nombre"`
	Email  string `json:"email"`
	Rol    string `json:"rol"`
	Activo bool   `json:"activo"`
}

// Mensaje es un mensaje dentro de un hilo.
type Mensaje struct {
	ID          string    `json:"id"`
	HiloID      string    `json:"hilo_id"`
	AutorSub    string    `json:"autor_sub"`
	AutorNombre string    `json:"autor_nombre"`
	Cuerpo      string    `json:"cuerpo"`
	CreadoEn    time.Time `json:"creado_en"`
}

// HiloResumen es una fila de la bandeja de mensajería.
type HiloResumen struct {
	ID               string       `json:"id"`
	Asunto           string       `json:"asunto"`
	ContextoTipo     string       `json:"contexto_tipo,omitempty"`
	ContextoID       string       `json:"contexto_id,omitempty"`
	ContextoEtiqueta string       `json:"contexto_etiqueta,omitempty"`
	OtroUsuario      Participante `json:"otro_usuario"`
	MiRol            string       `json:"mi_rol"`
	UltimoMensajeEn  time.Time    `json:"ultimo_mensaje_en"`
	UltimoMensaje    string       `json:"ultimo_mensaje"`
	UltimoAutorSub   string       `json:"ultimo_autor_sub"`
	NoLeidos         int          `json:"no_leidos"`
}

// HiloDetalle es el hilo con sus participantes y mensajes ordenados.
type HiloDetalle struct {
	HiloResumen
	Participantes []Participante `json:"participantes"`
	Mensajes      []Mensaje      `json:"mensajes"`
}

// BandejaPage es la respuesta paginada de la bandeja.
type BandejaPage struct {
	Carpeta       string        `json:"carpeta"`
	Hilos         []HiloResumen `json:"hilos"`
	Total         int           `json:"total"`
	Pagina        int           `json:"pagina"`
	PorPagina     int           `json:"por_pagina"`
	TotalPaginas  int           `json:"total_paginas"`
	NoLeidosTotal int           `json:"no_leidos_total"`
}

// CrearHiloInput contiene los datos de una conversación nueva.
type CrearHiloInput struct {
	DestinatarioSub string `json:"destinatario_sub"`
	Asunto          string `json:"asunto"`
	Cuerpo          string `json:"cuerpo"`
	EquipoID        string `json:"equipo_id"`
}

// CrearHiloResult es la respuesta de la creación del hilo.
type CrearHiloResult struct {
	ID     string `json:"id"`
	Asunto string `json:"asunto"`
}

// ResponderInput contiene el cuerpo de una respuesta.
type ResponderInput struct {
	Cuerpo string `json:"cuerpo"`
}

// --- Validaciones ---

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func normalizeUUID(raw string) (string, bool) {
	value := strings.ToLower(strings.TrimSpace(raw))
	if !uuidPattern.MatchString(value) {
		return "", false
	}
	return value, true
}

func cleanRequired(raw, label string, maxRunes int, allowNewlines bool) (string, error) {
	trimmed := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(trimmed)
	if length == 0 {
		return "", invalid("El campo «" + label + "» es obligatorio")
	}
	if length > maxRunes {
		return "", invalid("El campo «" + label + "» no puede superar " + itoa(maxRunes) + " caracteres")
	}
	for _, r := range trimmed {
		if r == '\n' || r == '\r' || r == '\t' {
			if allowNewlines {
				continue
			}
			return "", invalid("El campo «" + label + "» no puede contener saltos de línea")
		}
		if unicode.IsControl(r) {
			return "", invalid("El campo «" + label + "» contiene caracteres no permitidos")
		}
	}
	return trimmed, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

func normalizePage(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}
	return page, pageSize
}

func totalPages(total, pageSize int) int {
	if total <= 0 || pageSize <= 0 {
		return 0
	}
	return (total + pageSize - 1) / pageSize
}

func validateDate(raw, label string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if _, err := time.Parse("2006-01-02", trimmed); err != nil {
		return "", invalid("La fecha «" + label + "» debe tener el formato AAAA-MM-DD")
	}
	return trimmed, nil
}

func normalizeNotificacionFilter(filter NotificacionFilter) (NotificacionFilter, error) {
	filter.Page, filter.PageSize = normalizePage(filter.Page, filter.PageSize)
	filter.Tipo = strings.TrimSpace(filter.Tipo)
	if filter.Tipo != "" && !isNotificationType(filter.Tipo) {
		return NotificacionFilter{}, invalid("El tipo de notificación no es válido")
	}
	desde, err := validateDate(filter.Desde, "desde")
	if err != nil {
		return NotificacionFilter{}, err
	}
	hasta, err := validateDate(filter.Hasta, "hasta")
	if err != nil {
		return NotificacionFilter{}, err
	}
	if desde != "" && hasta != "" && desde > hasta {
		return NotificacionFilter{}, invalid("La fecha «desde» no puede ser posterior a «hasta»")
	}
	filter.Desde, filter.Hasta = desde, hasta
	return filter, nil
}

func validateComunicadoInput(input ComunicadoInput) (ComunicadoInput, error) {
	titulo, err := cleanRequired(input.Titulo, "título", maxAsuntoLen, false)
	if err != nil {
		return ComunicadoInput{}, err
	}
	cuerpo, err := cleanRequired(input.Cuerpo, "cuerpo", maxCuerpoLen, true)
	if err != nil {
		return ComunicadoInput{}, err
	}
	tipo := strings.TrimSpace(input.DestinatarioTipo)
	rolID := strings.ToLower(strings.TrimSpace(input.RolID))
	switch tipo {
	case "todos":
		if rolID != "" {
			return ComunicadoInput{}, invalid("Un comunicado para todos los usuarios no lleva rol")
		}
	case "rol":
		if rolID == "" {
			return ComunicadoInput{}, invalid("Selecciona el rol destinatario del comunicado")
		}
		if _, ok := normalizeUUID(rolID); !ok {
			return ComunicadoInput{}, invalid("El rol seleccionado no es válido")
		}
	default:
		return ComunicadoInput{}, invalid("El destinatario debe ser «todos» o un rol")
	}
	return ComunicadoInput{
		Titulo:           titulo,
		Cuerpo:           cuerpo,
		DestinatarioTipo: tipo,
		RolID:            rolID,
		EnviarCorreo:     input.EnviarCorreo,
	}, nil
}

func validateCrearHiloInput(input CrearHiloInput) (CrearHiloInput, error) {
	destinatario := strings.TrimSpace(input.DestinatarioSub)
	if destinatario == "" {
		return CrearHiloInput{}, invalid("Selecciona un destinatario")
	}
	asunto, err := cleanRequired(input.Asunto, "asunto", maxAsuntoLen, false)
	if err != nil {
		return CrearHiloInput{}, err
	}
	cuerpo, err := cleanRequired(input.Cuerpo, "mensaje", maxCuerpoLen, true)
	if err != nil {
		return CrearHiloInput{}, err
	}
	equipoID := strings.ToLower(strings.TrimSpace(input.EquipoID))
	if equipoID != "" {
		normalized, ok := normalizeUUID(equipoID)
		if !ok {
			return CrearHiloInput{}, invalid("El equipo seleccionado no es válido")
		}
		equipoID = normalized
	}
	return CrearHiloInput{
		DestinatarioSub: destinatario,
		Asunto:          asunto,
		Cuerpo:          cuerpo,
		EquipoID:        equipoID,
	}, nil
}

func validateRespuestaInput(input ResponderInput) (ResponderInput, error) {
	cuerpo, err := cleanRequired(input.Cuerpo, "respuesta", maxCuerpoLen, true)
	if err != nil {
		return ResponderInput{}, err
	}
	return ResponderInput{Cuerpo: cuerpo}, nil
}

func validCorreo(email string) bool {
	email = strings.TrimSpace(email)
	if email == "" || len(email) > maxEmailLen || strings.ContainsAny(email, " \t\r\n") {
		return false
	}
	at := strings.LastIndex(email, "@")
	return at > 0 && at < len(email)-1 && strings.Contains(email[at+1:], ".")
}

// previewText recorta un texto para usarlo en notificaciones y asuntos.
func previewText(raw string, maxRunes int) string {
	trimmed := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(raw, "\r", " "), "\n", " "))
	if utf8.RuneCountInString(trimmed) <= maxRunes {
		return trimmed
	}
	runes := []rune(trimmed)
	return string(runes[:maxRunes]) + "…"
}
