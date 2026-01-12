package storage

import (
	"bytes"
	"context"
	"crawling-engine/config"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinioClient struct {
	client *minio.Client
}

func newMinioClient(conf config.Config) (StorageClient, error) {
	client, err := minio.New(conf.MinIOClient(), &minio.Options{
		Creds:  credentials.NewStaticV4(conf.MinIOUsername(), conf.MinIOPassword(), ""),
		Secure: false,
	})
	if err != nil {
		return nil, err
	}
	return &MinioClient{client: client}, nil
}

func (m *MinioClient) MakeBucket(ctx context.Context, bucketName string) error {
	exists, err := m.client.BucketExists(ctx, bucketName)
	if err != nil {
		return err
	}
	if !exists {
		return m.client.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
	}
	return nil
}

func (m *MinioClient) PutObject(ctx context.Context, bucketName, objectName string, data []byte, contentType string) error {
	_, err := m.client.PutObject(ctx, bucketName, objectName, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{ContentType: contentType})
	return err
}

func (m *MinioClient) DeleteObject(ctx context.Context, bucketName, objectName string) error {
	return m.client.RemoveObject(ctx, bucketName, objectName, minio.RemoveObjectOptions{})
}
