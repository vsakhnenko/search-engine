package storage

import (
	"bytes"
	"context"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"index-engine/config"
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

func (m *MinioClient) GetObject(ctx context.Context, bucketName, objectName string) ([]byte, error) {
	obj, err := m.client.GetObject(ctx, bucketName, objectName, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer obj.Close()

	buf := new(bytes.Buffer)
	_, err = buf.ReadFrom(obj)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
