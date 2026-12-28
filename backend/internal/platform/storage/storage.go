// Package storage encapsula el acceso a objetos en un bucket compatible con
// S3 (MinIO en el despliegue local). Cada servicio usa un cliente con
// credenciales limitadas a su propio bucket; el navegador nunca recibe estas
// credenciales ni una URL directa al almacenamiento (RNF-24).
package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
)

// ErrNotFound indica que el objeto solicitado no existe en el bucket.
var ErrNotFound = errors.New("objeto no encontrado")

// maxReadBytes acota la lectura de un objeto para no cargar en memoria
// archivos mayores de lo esperado. Los avatares tienen un límite de 512 KB.
const maxReadBytes = 4 << 20

// Config agrupa la configuración de acceso a un bucket S3.
type Config struct {
	Endpoint     string
	Region       string
	AccessKey    string
	SecretKey    string
	Bucket       string
	UsePathStyle bool
}

func (c Config) validate() error {
	if strings.TrimSpace(c.Endpoint) == "" {
		return errors.New("falta el endpoint de S3/MinIO")
	}
	if strings.TrimSpace(c.Region) == "" {
		return errors.New("falta la región de S3/MinIO")
	}
	if strings.TrimSpace(c.AccessKey) == "" || strings.TrimSpace(c.SecretKey) == "" {
		return errors.New("faltan las credenciales de S3/MinIO")
	}
	if strings.TrimSpace(c.Bucket) == "" {
		return errors.New("falta el bucket de S3/MinIO")
	}
	return nil
}

// Client realiza operaciones acotadas sobre un único bucket S3.
type Client struct {
	s3     *s3.Client
	bucket string
}

// New construye un cliente S3 para el bucket indicado. No realiza ninguna
// llamada de red; las operaciones abren conexión cuando se invocan.
func New(cfg Config) (*Client, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	awsCfg := aws.Config{
		Region:      cfg.Region,
		Credentials: credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
	}
	client := s3.NewFromConfig(awsCfg, func(options *s3.Options) {
		options.BaseEndpoint = aws.String(cfg.Endpoint)
		options.UsePathStyle = cfg.UsePathStyle
	})
	return &Client{s3: client, bucket: cfg.Bucket}, nil
}

// Put sube un objeto con la clave y el tipo de contenido indicados.
func (c *Client) Put(ctx context.Context, key string, data []byte, contentType string) error {
	if c == nil || c.s3 == nil {
		return errors.New("cliente S3 no inicializado")
	}
	_, err := c.s3.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(c.bucket),
		Key:           aws.String(key),
		Body:          bytes.NewReader(data),
		ContentLength: aws.Int64(int64(len(data))),
		ContentType:   aws.String(contentType),
	})
	if err != nil {
		return fmt.Errorf("no se pudo subir el objeto a S3: %w", err)
	}
	return nil
}

// Get descarga el objeto indicado. Devuelve ErrNotFound si no existe.
func (c *Client) Get(ctx context.Context, key string) ([]byte, error) {
	if c == nil || c.s3 == nil {
		return nil, errors.New("cliente S3 no inicializado")
	}
	out, err := c.s3.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if isNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("no se pudo leer el objeto de S3: %w", err)
	}
	defer out.Body.Close()

	data, err := io.ReadAll(io.LimitReader(out.Body, maxReadBytes+1))
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer el contenido del objeto: %w", err)
	}
	if len(data) > maxReadBytes {
		return nil, errors.New("el objeto supera el tamaño máximo permitido")
	}
	return data, nil
}

// Delete elimina el objeto indicado. Si ya no existía, no se considera error:
// la operación es idempotente.
func (c *Client) Delete(ctx context.Context, key string) error {
	if c == nil || c.s3 == nil {
		return errors.New("cliente S3 no inicializado")
	}
	_, err := c.s3.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(key),
	})
	if err != nil && !isNotFound(err) {
		return fmt.Errorf("no se pudo eliminar el objeto de S3: %w", err)
	}
	return nil
}

func isNotFound(err error) bool {
	var apiErr smithy.APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	switch apiErr.ErrorCode() {
	case "NoSuchKey", "NotFound", "NoSuchBucket":
		return true
	default:
		return false
	}
}
