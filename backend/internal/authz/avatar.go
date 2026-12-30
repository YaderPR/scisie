package authz

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"strings"

	_ "golang.org/x/image/webp"
)

const (
	maxAvatarBytes     = 512 * 1024
	maxAvatarDimension = 4096
	maxAvatarPixels    = 16_000_000
)

// AvatarStorage es el contrato mínimo con el almacenamiento de objetos para
// los avatares. Se define aquí para poder probar el servicio con un doble.
type AvatarStorage interface {
	Put(ctx context.Context, key string, data []byte, contentType string) error
	Get(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
}

// avatarImage es el resultado validado de un archivo de avatar.
type avatarImage struct {
	Data      []byte
	Mime      string
	Extension string
	Sha256    string
	Size      int
	Width     int
	Height    int
}

// validateAvatarImage comprueba el tamaño, la firma (magic bytes) y la
// decodificación real de la imagen. Solo admite PNG, JPEG y WebP; SVG u otro
// contenido activo se rechaza (RNF-23).
func validateAvatarImage(data []byte) (*avatarImage, error) {
	if len(data) == 0 {
		return nil, invalid("El archivo del avatar está vacío")
	}
	if len(data) > maxAvatarBytes {
		return nil, ErrAvatarTooLarge
	}
	if looksLikeSVG(data) {
		return nil, invalid("No se admiten imágenes SVG; usa PNG, JPEG o WebP")
	}

	mime, extension, expectedFormat, ok := detectAvatarSignature(data)
	if !ok {
		return nil, invalid("El avatar debe ser una imagen PNG, JPEG o WebP válida")
	}

	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || format != expectedFormat || cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, invalid("El avatar no es una imagen válida")
	}
	if int64(cfg.Width) > maxAvatarDimension || int64(cfg.Height) > maxAvatarDimension ||
		int64(cfg.Width)*int64(cfg.Height) > maxAvatarPixels {
		return nil, invalid("La imagen del avatar supera las dimensiones máximas permitidas (4096×4096)")
	}

	decoded, decodedFormat, err := image.Decode(bytes.NewReader(data))
	if err != nil || decodedFormat != expectedFormat {
		return nil, invalid("El avatar no es una imagen válida")
	}
	bounds := decoded.Bounds()
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		return nil, invalid("El avatar no es una imagen válida")
	}

	sum := sha256.Sum256(data)
	return &avatarImage{
		Data:      data,
		Mime:      mime,
		Extension: extension,
		Sha256:    hex.EncodeToString(sum[:]),
		Size:      len(data),
		Width:     cfg.Width,
		Height:    cfg.Height,
	}, nil
}

// looksLikeSVG detecta documentos SVG o XML con etiqueta <svg en el inicio del
// contenido para dar un mensaje claro; de todos modos la firma y la
// decodificación ya rechazarían cualquier formato que no sea PNG/JPEG/WebP.
func looksLikeSVG(data []byte) bool {
	limit := len(data)
	if limit > 1024 {
		limit = 1024
	}
	prefix := strings.ToLower(strings.TrimSpace(string(bytes.TrimPrefix(data[:limit], []byte{0xef, 0xbb, 0xbf}))))
	return strings.HasPrefix(prefix, "<svg") || strings.Contains(prefix, "<svg")
}

func detectAvatarSignature(data []byte) (mime, extension, format string, ok bool) {
	switch {
	case len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}):
		return "image/png", "png", "png", true
	case len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff:
		return "image/jpeg", "jpg", "jpeg", true
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "image/webp", "webp", "webp", true
	default:
		return "", "", "", false
	}
}

// newAvatarKey genera una clave aleatoria en el bucket de avatares con el
// prefijo del usuario: usuarios/<sub>/<uuid>.<ext>. El nombre no se deriva del
// archivo original para no filtrar datos del cliente (RNF-23).
func newAvatarKey(sub, extension string) (string, error) {
	if !isRauthyID(sub) {
		return "", fmt.Errorf("identificador de usuario inválido para la clave de avatar")
	}
	switch extension {
	case "png", "jpg", "webp":
	default:
		return "", fmt.Errorf("extensión de avatar no permitida: %q", extension)
	}

	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("no se pudo generar la clave aleatoria del avatar: %w", err)
	}
	raw[6] = (raw[6] & 0x0f) | 0x40 // versión 4
	raw[8] = (raw[8] & 0x3f) | 0x80 // variante RFC 4122
	return fmt.Sprintf(
		"usuarios/%s/%x-%x-%x-%x-%x.%s",
		sub,
		raw[0:4], raw[4:6], raw[6:8], raw[8:10], raw[10:16],
		extension,
	), nil
}
