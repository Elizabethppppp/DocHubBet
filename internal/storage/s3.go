package storage

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Storage struct {
	Client     *s3.Client
	BucketName string
	Region     string
	Endpoint   string
}

type S3Config struct {
	Bucket          string
	Region          string
	AccessKey       string
	SecretAccessKey string
	Endpoint        string
	UseSSL          bool
}

func NewS3Storage(cfg S3Config) (*S3Storage, error) {
	log.Printf("🔧 Инициализация S3: bucket=%s, region=%s, endpoint=%s, accessKey=%s",
		cfg.Bucket, cfg.Region, cfg.Endpoint, cfg.AccessKey[:8]+"...")
	// Создаем кастомный credentials provider
	creds := credentials.NewStaticCredentialsProvider(
		cfg.AccessKey,
		cfg.SecretAccessKey,
		"",
	)

	// Настраиваем конфигурацию AWS
	awsCfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithCredentialsProvider(creds),
		config.WithRegion(cfg.Region),
	)
	if err != nil {
		return nil, fmt.Errorf("ошибка загрузки AWS config: %w", err)
	}

	// Создаем S3 клиент с кастомным endpoint если указан
	var client *s3.Client
	if cfg.Endpoint != "" {
		client = s3.NewFromConfig(awsCfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(cfg.Endpoint)
		})
	} else {
		client = s3.NewFromConfig(awsCfg)
	}

	log.Printf("✅ S3 клиент создан успешно")
	return &S3Storage{
		Client:     client,
		BucketName: cfg.Bucket,
		Region:     cfg.Region,
		Endpoint:   cfg.Endpoint,
	}, nil
}

// GenerateUploadURL генерирует presigned URL для загрузки файла
func (s *S3Storage) GenerateUploadURL(filename string) (string, error) {
	key := fmt.Sprintf("documents/%d-%s", time.Now().Unix(), filename)
	presignClient := s3.NewPresignClient(s.Client)

	input := &s3.PutObjectInput{
		Bucket: aws.String(s.BucketName),
		Key:    aws.String(key),
	}

	req, err := presignClient.PresignPutObject(context.TODO(), input, func(opts *s3.PresignOptions) {
		opts.Expires = 15 * time.Minute
	})
	if err != nil {
		return "", fmt.Errorf("ошибка генерации URL: %w", err)
	}

	return req.URL, nil
}

// GenerateDownloadURL генерирует presigned URL для скачивания файла
func (s *S3Storage) GenerateDownloadURL(key string) (string, error) {
	log.Printf("🔧 GenerateDownloadURL: key=%s, bucket=%s", key, s.BucketName)

	presignClient := s3.NewPresignClient(s.Client)

	input := &s3.GetObjectInput{
		Bucket: aws.String(s.BucketName),
		Key:    aws.String(key),
	}

	req, err := presignClient.PresignGetObject(context.TODO(), input, func(opts *s3.PresignOptions) {
		opts.Expires = 7 * 24 * time.Hour
	})
	if err != nil {
		log.Printf("❌ Ошибка генерации presigned URL: %v", err)
		return "", fmt.Errorf("failed to presign download URL: %w", err)
	}

	log.Printf("✅ Presigned URL сгенерирован, expires: 15min")
	return req.URL, nil
}

// UploadFile загружает файл в S3
func (s *S3Storage) UploadFile(ctx context.Context, key string, file []byte, contentType string) (string, error) {
	log.Printf("UploadFile: key=%s, content-type=%s", key, contentType)

	input := &s3.PutObjectInput{
		Bucket:      aws.String(s.BucketName),
		Key:         aws.String(key),
		Body:        bytes.NewReader(file),
		ContentType: aws.String(contentType),
	}

	_, err := s.Client.PutObject(ctx, input)
	if err != nil {
		log.Printf("❌ Ошибка загрузки в S3: %v", err)
		return "", fmt.Errorf("failed to upload file to S3: %w", err)
	}

	log.Printf("✅ Файл загружен в S3: %s", key)
	return key, nil // Возвращаем ключ, а не URL
}

// DeleteFile удаляет файл из S3
func (s *S3Storage) DeleteFile(ctx context.Context, key string) error {
	input := &s3.DeleteObjectInput{
		Bucket: aws.String(s.BucketName),
		Key:    aws.String(key),
	}

	_, err := s.Client.DeleteObject(ctx, input)
	if err != nil {
		return fmt.Errorf("ошибка удаления файла из S3: %w", err)
	}

	return nil
}

// UploadPublicFile загружает файл в S3 с публичным доступом для чтения
func (s *S3Storage) UploadPublicFile(ctx context.Context, key string, file []byte, contentType string) (string, error) {
	log.Printf("🔧 UploadPublicFile: key=%s, content-type=%s, file-size=%d", key, contentType, len(file))

	input := &s3.PutObjectInput{
		Bucket:      aws.String(s.BucketName),
		Key:         aws.String(key),
		Body:        bytes.NewReader(file),
		ContentType: aws.String(contentType),
		// УБИРАЕМ ACL: ACL: types.ObjectCannedACLPublicRead,
	}

	_, err := s.Client.PutObject(ctx, input)
	if err != nil {
		log.Printf("❌ Ошибка загрузки в S3: %v", err)
		return "", fmt.Errorf("failed to upload file to S3: %w", err)
	}

	// URL все равно будет публичным, если bucket policy разрешает
	fileURL := fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", s.BucketName, s.Region, key)

	log.Printf("✅ Файл загружен: %s", fileURL)
	return fileURL, nil
}
