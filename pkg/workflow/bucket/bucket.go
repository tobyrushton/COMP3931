package bucket

import "context"

type Bucket interface {
	GetOutput(context.Context, string) (map[string]any, error)
	Close() error
}

func NewBucket(ctx context.Context, bucketName string) (Bucket, error) {
	return NewS3Bucket(ctx, bucketName)
}
