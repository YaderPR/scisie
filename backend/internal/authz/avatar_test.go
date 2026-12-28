package authz

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"regexp"
	"strings"
	"testing"
	"time"
)

const validAvatarSub = "6zvIxhQH5tk3b4QQVPBsTAnC"

// testPNG genera un PNG válido pequeño para las pruebas.
func testPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x * 60), G: uint8(y * 60), B: 120, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("no se pudo codificar el PNG de prueba: %v", err)
	}
	return buf.Bytes()
}

func testJPEG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatalf("no se pudo codificar el JPEG de prueba: %v", err)
	}
	return buf.Bytes()
}

// testWebP es un WebP VP8 válido de 2x2 generado con ImageMagick.
func testWebP(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString("UklGRiwAAABXRUJQVlA4ICAAAABwAQCdASoCAAIAAgA0JZQCdAFAAAD++nlQm7DtyfhUAA==")
	if err != nil {
		t.Fatalf("fixture WebP inválido: %v", err)
	}
	return data
}

func TestValidateAvatarImageAceptaFormatosPermitidos(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		wantMime string
		wantExt  string
	}{
		{name: "png", data: testPNG(t), wantMime: "image/png", wantExt: "png"},
		{name: "jpeg", data: testJPEG(t), wantMime: "image/jpeg", wantExt: "jpg"},
		{name: "webp", data: testWebP(t), wantMime: "image/webp", wantExt: "webp"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			img, err := validateAvatarImage(tc.data)
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if img.Mime != tc.wantMime || img.Extension != tc.wantExt {
				t.Fatalf("mime/ext = %q/%q; se esperaba %q/%q", img.Mime, img.Extension, tc.wantMime, tc.wantExt)
			}
			if img.Size != len(tc.data) {
				t.Fatalf("size = %d; se esperaba %d", img.Size, len(tc.data))
			}
			sum := sha256.Sum256(tc.data)
			if img.Sha256 != hex.EncodeToString(sum[:]) {
				t.Fatalf("sha256 = %q; no coincide con el contenido", img.Sha256)
			}
		})
	}
}

func TestValidateAvatarImageRechazaContenidoInvalido(t *testing.T) {
	validPNG := testPNG(t)
	truncatedPNG := validPNG[:len(validPNG)-8]

	// PNG válido con lado mayor que 4096 px: se codifica una fila de 4097 px.
	wide := image.NewGray(image.Rect(0, 0, 4097, 1))
	var wideBuf bytes.Buffer
	if err := png.Encode(&wideBuf, wide); err != nil {
		t.Fatalf("no se pudo codificar el PNG ancho: %v", err)
	}

	tests := []struct {
		name    string
		data    []byte
		wantErr error
	}{
		{name: "vacío", data: nil},
		{name: "demasiado grande", data: bytes.Repeat([]byte{0x89}, maxAvatarBytes+1), wantErr: ErrAvatarTooLarge},
		{name: "svg", data: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)},
		{name: "html", data: []byte("<html><body>hola</body></html>")},
		{name: "gif no permitido", data: []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;")},
		{name: "texto aleatorio", data: []byte("esto no es una imagen")},
		{name: "png truncado", data: truncatedPNG},
		{name: "dimensiones excesivas", data: wideBuf.Bytes()},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := validateAvatarImage(tc.data)
			if err == nil {
				t.Fatal("se esperaba un error de validación")
			}
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("error = %v; se esperaba %v", err, tc.wantErr)
				}
				return
			}
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("se esperaba ValidationError; se obtuvo %v", err)
			}
		})
	}
}

func TestNewAvatarKey(t *testing.T) {
	pattern := regexp.MustCompile(`^usuarios/` + regexp.QuoteMeta(validAvatarSub) + `/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\.jpg$`)
	first, err := newAvatarKey(validAvatarSub, "jpg")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if !pattern.MatchString(first) {
		t.Fatalf("clave inesperada: %q", first)
	}
	second, err := newAvatarKey(validAvatarSub, "jpg")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if first == second {
		t.Fatal("dos claves generadas no deben coincidir")
	}
	for _, badExt := range []string{"gif", "svg", ""} {
		if _, err := newAvatarKey(validAvatarSub, badExt); err == nil {
			t.Fatalf("se esperaba error con extensión %q", badExt)
		}
	}
	for _, badSub := range []string{"", "11111111-1111-4111-8111-111111111111", "6zvIxhQH5tk3b4QQVPBsTAnC!"} {
		if _, err := newAvatarKey(badSub, "png"); err == nil {
			t.Fatalf("se esperaba error con sub %q", badSub)
		}
	}
}

type fakeAvatarRepository struct {
	exists       bool
	existsErr    error
	replaceFn    func(ctx context.Context, sub, objectKey, mime string, size int, sha256Hex string) (*Avatar, string, error)
	getFn        func(ctx context.Context, sub string) (*Avatar, string, error)
	replaceCalls int
	replaceKey   string
	replaceMime  string
	replaceSize  int
	replaceHash  string
	getCalls     int
}

func (f *fakeAvatarRepository) userExists(context.Context, string) (bool, error) {
	return f.exists, f.existsErr
}

func (f *fakeAvatarRepository) replaceAvatar(ctx context.Context, sub, objectKey, mime string, size int, sha256Hex string) (*Avatar, string, error) {
	f.replaceCalls++
	f.replaceKey = objectKey
	f.replaceMime = mime
	f.replaceSize = size
	f.replaceHash = sha256Hex
	if f.replaceFn != nil {
		return f.replaceFn(ctx, sub, objectKey, mime, size, sha256Hex)
	}
	return &Avatar{Mime: mime, TamanoBytes: size, Sha256: sha256Hex, ActualizadoEn: time.Now()}, "", nil
}

func (f *fakeAvatarRepository) getAvatar(ctx context.Context, sub string) (*Avatar, string, error) {
	f.getCalls++
	if f.getFn != nil {
		return f.getFn(ctx, sub)
	}
	return nil, "", ErrAvatarNotFound
}

type fakeAvatarStorage struct {
	putCalls int
	putKey   string
	putData  []byte
	putMime  string
	putErr   error

	getCalls int
	getKey   string
	getData  []byte
	getErr   error

	deleteCalls int
	deleted     []string
	deleteErr   error
}

func (f *fakeAvatarStorage) Put(_ context.Context, key string, data []byte, contentType string) error {
	f.putCalls++
	f.putKey = key
	f.putData = append([]byte(nil), data...)
	f.putMime = contentType
	return f.putErr
}

func (f *fakeAvatarStorage) Get(_ context.Context, key string) ([]byte, error) {
	f.getCalls++
	f.getKey = key
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.getData, nil
}

func (f *fakeAvatarStorage) Delete(_ context.Context, key string) error {
	f.deleteCalls++
	f.deleted = append(f.deleted, key)
	return f.deleteErr
}

func newAvatarTestService(repo *fakeAvatarRepository, store *fakeAvatarStorage) *Service {
	return &Service{avatarRepo: repo, avatarStore: store, logger: testLogger()}
}

func TestUpdateAvatarSubeObjetoYReemplazaAnterior(t *testing.T) {
	pngData := testPNG(t)
	sum := sha256.Sum256(pngData)
	newMeta := &Avatar{
		Mime:          "image/png",
		TamanoBytes:   len(pngData),
		Sha256:        hex.EncodeToString(sum[:]),
		ActualizadoEn: time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC),
	}
	oldKey := "usuarios/" + validAvatarSub + "/anterior.png"
	repo := &fakeAvatarRepository{
		exists: true,
		replaceFn: func(_ context.Context, _, _, mime string, size int, sha string) (*Avatar, string, error) {
			if mime != newMeta.Mime || size != newMeta.TamanoBytes || sha != newMeta.Sha256 {
				t.Fatalf("metadatos enviados al repositorio incorrectos: %s/%d/%s", mime, size, sha)
			}
			return newMeta, oldKey, nil
		},
	}
	store := &fakeAvatarStorage{}
	svc := newAvatarTestService(repo, store)

	got, err := svc.UpdateAvatar(context.Background(), "otroActor1234567890123", validAvatarSub, pngData)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if got != newMeta {
		t.Fatalf("avatar devuelto = %+v", got)
	}
	if store.putCalls != 1 || store.putMime != "image/png" || !bytes.Equal(store.putData, pngData) {
		t.Fatalf("Put inesperado: calls=%d mime=%q", store.putCalls, store.putMime)
	}
	if !strings.HasPrefix(store.putKey, "usuarios/"+validAvatarSub+"/") || !strings.HasSuffix(store.putKey, ".png") {
		t.Fatalf("clave de objeto inesperada: %q", store.putKey)
	}
	if repo.replaceCalls != 1 || repo.replaceKey != store.putKey {
		t.Fatalf("el repositorio no recibió la misma clave subida")
	}
	if len(store.deleted) != 1 || store.deleted[0] != oldKey {
		t.Fatalf("objetos eliminados = %v; se esperaba el anterior %q", store.deleted, oldKey)
	}
}

func TestUpdateAvatarCompensaSiFallaElRegistroDeMetadatos(t *testing.T) {
	pngData := testPNG(t)
	repo := &fakeAvatarRepository{
		exists: true,
		replaceFn: func(context.Context, string, string, string, int, string) (*Avatar, string, error) {
			return nil, "", errors.New("base de datos caída")
		},
	}
	store := &fakeAvatarStorage{}
	svc := newAvatarTestService(repo, store)

	if _, err := svc.UpdateAvatar(context.Background(), validAvatarSub, validAvatarSub, pngData); err == nil {
		t.Fatal("se esperaba el error del repositorio")
	}
	if store.putCalls != 1 {
		t.Fatalf("Put calls = %d; se esperaba 1", store.putCalls)
	}
	if len(store.deleted) != 1 || store.deleted[0] != store.putKey {
		t.Fatalf("se debió compensar eliminando el objeto nuevo %q; eliminados=%v", store.putKey, store.deleted)
	}
}

func TestUpdateAvatarFallaCerradoSiMinioNoEstaDisponible(t *testing.T) {
	repo := &fakeAvatarRepository{exists: true}
	store := &fakeAvatarStorage{putErr: errors.New("minio no responde")}
	svc := newAvatarTestService(repo, store)

	_, err := svc.UpdateAvatar(context.Background(), validAvatarSub, validAvatarSub, testPNG(t))
	if !errors.Is(err, ErrStorage) {
		t.Fatalf("error = %v; se esperaba ErrStorage", err)
	}
	if repo.replaceCalls != 0 {
		t.Fatal("no se deben tocar los metadatos si falla la subida")
	}
}

func TestUpdateAvatarValidaEntradaAntesDeSubir(t *testing.T) {
	repo := &fakeAvatarRepository{exists: true}
	store := &fakeAvatarStorage{}
	svc := newAvatarTestService(repo, store)

	_, err := svc.UpdateAvatar(context.Background(), validAvatarSub, validAvatarSub, []byte("<svg></svg>"))
	var validationErr *ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("error = %v; se esperaba ValidationError", err)
	}
	if store.putCalls != 0 || repo.replaceCalls != 0 {
		t.Fatal("una imagen inválida no debe tocar MinIO ni PostgreSQL")
	}

	if _, err := svc.UpdateAvatar(context.Background(), validAvatarSub, "11111111-1111-4111-8111-111111111111", testPNG(t)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v; se esperaba ErrNotFound para sub inválido", err)
	}
	if _, err := svc.UpdateAvatar(context.Background(), validAvatarSub, validAvatarSub, bytes.Repeat([]byte{'x'}, maxAvatarBytes+1)); !errors.Is(err, ErrAvatarTooLarge) {
		t.Fatalf("error = %v; se esperaba ErrAvatarTooLarge", err)
	}
}

func TestUpdateAvatarRechazaUsuarioInexistente(t *testing.T) {
	repo := &fakeAvatarRepository{exists: false}
	store := &fakeAvatarStorage{}
	svc := newAvatarTestService(repo, store)

	if _, err := svc.UpdateAvatar(context.Background(), validAvatarSub, validAvatarSub, testPNG(t)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v; se esperaba ErrNotFound", err)
	}
	if store.putCalls != 0 {
		t.Fatal("no se debe subir un avatar para un usuario inexistente")
	}
}

func TestGetAvatarDevuelveMetadatosYBinario(t *testing.T) {
	pngData := testPNG(t)
	meta := &Avatar{Mime: "image/png", TamanoBytes: len(pngData), Sha256: strings.Repeat("c", 64), ActualizadoEn: time.Now()}
	key := "usuarios/" + validAvatarSub + "/avatar.png"
	repo := &fakeAvatarRepository{
		getFn: func(context.Context, string) (*Avatar, string, error) {
			return meta, key, nil
		},
	}
	store := &fakeAvatarStorage{getData: pngData}
	svc := newAvatarTestService(repo, store)

	gotMeta, data, err := svc.GetAvatar(context.Background(), validAvatarSub)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if gotMeta != meta || !bytes.Equal(data, pngData) {
		t.Fatalf("resultado inesperado")
	}
	if store.getKey != key {
		t.Fatalf("clave leída = %q; se esperaba %q", store.getKey, key)
	}
}

func TestGetAvatarManejaAusenciaYFalloDeAlmacenamiento(t *testing.T) {
	svc := newAvatarTestService(&fakeAvatarRepository{}, &fakeAvatarStorage{})
	if _, _, err := svc.GetAvatar(context.Background(), validAvatarSub); !errors.Is(err, ErrAvatarNotFound) {
		t.Fatalf("error = %v; se esperaba ErrAvatarNotFound", err)
	}

	meta := &Avatar{Mime: "image/png", TamanoBytes: 10, Sha256: strings.Repeat("d", 64)}
	repo := &fakeAvatarRepository{
		getFn: func(context.Context, string) (*Avatar, string, error) {
			return meta, "usuarios/" + validAvatarSub + "/avatar.png", nil
		},
	}
	store := &fakeAvatarStorage{getErr: errors.New("minio caído")}
	svc = newAvatarTestService(repo, store)
	if _, _, err := svc.GetAvatar(context.Background(), validAvatarSub); !errors.Is(err, ErrStorage) {
		t.Fatalf("error = %v; se esperaba ErrStorage", err)
	}

	if _, _, err := svc.GetAvatar(context.Background(), "11111111-1111-4111-8111-111111111111"); !errors.Is(err, ErrAvatarNotFound) {
		t.Fatalf("error = %v; se esperaba ErrAvatarNotFound para sub inválido", err)
	}
}
