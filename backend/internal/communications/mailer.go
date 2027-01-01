package communications

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"
)

// Mailer abstrae el envío de un correo ya renderizado. En pruebas se
// reemplaza por un doble que simula éxito o fallo SMTP.
type Mailer interface {
	Send(ctx context.Context, to, subject, html, text string) error
}

// SMTPMailer envía correos con net/smtp. Soporta conexión sin cifrar (Mailpit
// local), STARTTLS y TLS implícito según TLSMode.
type SMTPMailer struct {
	host     string
	port     string
	user     string
	password string
	from     string
	tlsMode  string
	timeout  time.Duration
}

// NewSMTPMailer construye el emisor SMTP a partir de la configuración.
func NewSMTPMailer(host, port, user, password, from, tlsMode string) *SMTPMailer {
	if strings.TrimSpace(port) == "" {
		port = "25"
	}
	if strings.TrimSpace(from) == "" {
		from = "SCISIE <no-reply@scisie.local>"
	}
	return &SMTPMailer{
		host:     strings.TrimSpace(host),
		port:     strings.TrimSpace(port),
		user:     user,
		password: password,
		from:     strings.TrimSpace(from),
		tlsMode:  strings.ToLower(strings.TrimSpace(tlsMode)),
		timeout:  10 * time.Second,
	}
}

// Send entrega un correo multipart/alternative (texto + HTML) al servidor
// SMTP configurado. Devuelve error si la conexión, autenticación o DATA
// fallan, para que el worker aplique backoff.
func (m *SMTPMailer) Send(ctx context.Context, to, subject, html, text string) error {
	if m == nil || m.host == "" {
		return errors.New("servidor SMTP no configurado")
	}
	fromAddr := m.from
	if parsed, err := mail.ParseAddress(m.from); err == nil {
		fromAddr = parsed.Address
	}
	toAddr := strings.TrimSpace(to)
	if parsed, err := mail.ParseAddress(toAddr); err == nil {
		toAddr = parsed.Address
	}
	if toAddr == "" || strings.ContainsAny(toAddr, "\r\n") {
		return errors.New("destinatario SMTP inválido")
	}
	if strings.ContainsAny(subject, "\r\n") {
		return errors.New("asunto SMTP inválido")
	}

	addr := net.JoinHostPort(m.host, m.port)
	dialer := &net.Dialer{Timeout: m.timeout}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("conexión SMTP rechazada: %w", err)
	}
	defer conn.Close()
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(m.timeout))
	}

	tlsConfig := &tls.Config{
		ServerName:         m.host,
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: m.tlsMode == "danger-insecure", //nolint:gosec // solo para Mailpit local
	}
	if m.tlsMode == "tls" {
		tlsConn := tls.Client(conn, tlsConfig)
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			return fmt.Errorf("TLS SMTP fallido: %w", err)
		}
		conn = tlsConn
	}

	client, err := smtp.NewClient(conn, m.host)
	if err != nil {
		return fmt.Errorf("saludo SMTP fallido: %w", err)
	}
	defer func() { _ = client.Quit() }()

	if m.tlsMode == "starttls" || m.tlsMode == "danger-insecure" {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(tlsConfig); err != nil {
				return fmt.Errorf("STARTTLS fallido: %w", err)
			}
		}
	}
	if m.user != "" {
		if err := client.Auth(smtp.PlainAuth("", m.user, m.password, m.host)); err != nil {
			return fmt.Errorf("autenticación SMTP fallida: %w", err)
		}
	}
	if err := client.Mail(fromAddr); err != nil {
		return fmt.Errorf("SMTP MAIL FROM rechazado: %w", err)
	}
	if err := client.Rcpt(toAddr); err != nil {
		return fmt.Errorf("SMTP RCPT TO rechazado: %w", err)
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("SMTP DATA rechazado: %w", err)
	}
	message, err := buildEmailMessage(m.from, toAddr, subject, html, text)
	if err != nil {
		return err
	}
	if _, err := writer.Write(message); err != nil {
		_ = writer.Close()
		return fmt.Errorf("envío SMTP fallido: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("cierre SMTP fallido: %w", err)
	}
	return nil
}

func buildEmailMessage(from, to, subject, html, text string) ([]byte, error) {
	var boundaryBytes [16]byte
	if _, err := rand.Read(boundaryBytes[:]); err != nil {
		return nil, err
	}
	boundary := hex.EncodeToString(boundaryBytes[:])

	var buf bytes.Buffer
	writeHeader := func(name, value string) {
		buf.WriteString(name + ": " + value + "\r\n")
	}
	writeHeader("From", sanitizeHeader(from))
	writeHeader("To", sanitizeHeader(to))
	writeHeader("Subject", mime.QEncoding.Encode("utf-8", subject))
	writeHeader("Date", time.Now().Format(time.RFC1123Z))
	writeHeader("MIME-Version", "1.0")
	writeHeader("Content-Type", "multipart/alternative; boundary=\""+boundary+"\"")
	buf.WriteString("\r\n")

	writer := multipart.NewWriter(&buf)
	if err := writer.SetBoundary(boundary); err != nil {
		return nil, err
	}
	for _, part := range []struct {
		contentType string
		body        string
	}{
		{"text/plain; charset=utf-8", text},
		{"text/html; charset=utf-8", html},
	} {
		header := make(map[string][]string)
		header["Content-Type"] = []string{part.contentType}
		header["Content-Transfer-Encoding"] = []string{"quoted-printable"}
		section, err := writer.CreatePart(header)
		if err != nil {
			return nil, err
		}
		qp := quotedprintable.NewWriter(section)
		if _, err := qp.Write([]byte(part.body)); err != nil {
			return nil, err
		}
		if err := qp.Close(); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func sanitizeHeader(value string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(value)
}
