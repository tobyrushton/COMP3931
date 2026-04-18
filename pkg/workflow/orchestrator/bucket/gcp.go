package bucket

import (
	"context"
	"encoding/json"

	"cloud.google.com/go/storage"
)

type GCPBucket struct {
	client     *storage.Client
	bucketName string
}

func NewGCPBucket(ctx context.Context, bucketName string) (*GCPBucket, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, err
	}

	return &GCPBucket{
		client:     client,
		bucketName: bucketName,
	}, nil
}

func (b *GCPBucket) GetOutput(ctx context.Context, key string) (map[string]any, error) {
	bucket := b.client.Bucket(b.bucketName)
	obj := bucket.Object(key)

	reader, err := obj.NewReader(ctx)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	var result map[string]any
	err = json.NewDecoder(reader).Decode(&result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (b *GCPBucket) Close() error {
	return b.client.Close()
}
