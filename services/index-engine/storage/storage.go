package storage

import (
	"context"
	"fmt"
	"index-engine/config"
)

type StorageClient interface {
	MakeBucket(ctx context.Context, bucketName string) error
	GetObject(ctx context.Context, bucketName, objectName string) ([]byte, error)
}

func NewStorageClient(backend string, conf config.Config) (StorageClient, error) {
	switch backend {
	case "minio":
		return newMinioClient(conf)
	default:
		return nil, fmt.Errorf("unsupported backend: %s", backend)
	}
}
