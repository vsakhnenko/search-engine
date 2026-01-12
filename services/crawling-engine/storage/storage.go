package storage

import (
	"context"
	"crawling-engine/config"
	"fmt"
)

type StorageClient interface {
	MakeBucket(ctx context.Context, bucketName string) error
	PutObject(ctx context.Context, bucketName, objectName string, data []byte, contentType string) error
	DeleteObject(ctx context.Context, bucketName, objectName string) error
}

func NewStorageClient(backend string, conf config.Config) (StorageClient, error) {
	switch backend {
	case "minio":
		return newMinioClient(conf)
	default:
		return nil, fmt.Errorf("unsupported backend: %s", backend)
	}
}
