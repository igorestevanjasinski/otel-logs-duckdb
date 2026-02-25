package storage

import (
	"bytes"
	"context"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// S3Config configures the S3/MinIO client.
type S3Config struct {
	Endpoint  string
	Region   string
	Bucket   string
	AccessKey string
	SecretKey string
	PathStyle bool
}

// S3Storage implements Storage using S3 or MinIO.
type S3Storage struct {
	client *s3.Client
	bucket string
}

// NewS3 creates an S3 storage client (works with MinIO via custom endpoint).
func NewS3(ctx context.Context, cfg S3Config) (*S3Storage, error) {
	resolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		if cfg.Endpoint != "" {
			return aws.Endpoint{URL: cfg.Endpoint, SigningRegion: cfg.Region}, nil
		}
		return aws.Endpoint{}, &aws.EndpointNotFoundError{}
	})
	opt := []func(*config.LoadOptions) error{
		config.WithRegion(cfg.Region),
		config.WithEndpointResolverWithOptions(resolver),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, "")),
	}
	c, err := config.LoadDefaultConfig(ctx, opt...)
	if err != nil {
		return nil, err
	}
	clientOpts := []func(*s3.Options){
		func(o *s3.Options) {
			o.UsePathStyle = cfg.PathStyle
		},
	}
	client := s3.NewFromConfig(c, clientOpts...)
	return &S3Storage{client: client, bucket: cfg.Bucket}, nil
}


// Put uploads the reader to s3://bucket/key.
func (s *S3Storage) Put(ctx context.Context, key string, r io.Reader, metadata map[string]string) error {
	body, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	_, err = s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
		Body:   bytes.NewReader(body),
	})
	return err
}
