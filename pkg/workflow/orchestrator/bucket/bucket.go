package bucket

import (
	"bytes"
	"context"
	"fmt"

	"github.com/tobyrushton/COMP3931/pkg/schema"
)

//go:generate go tool counterfeiter -generate

//counterfeiter:generate -o ../../../../tests/fakes/bucket.go . Bucket
type Bucket interface {
	GetOutput(context.Context, string) (map[string]any, error)
	Close() error
	Put(context.Context, string, *bytes.Buffer) error
	GetInvokations(context.Context, string) ([]string, error)
}

type BucketFactory func(context.Context, schema.CloudProvider, string) (Bucket, error)

func NewBucket(ctx context.Context, provider schema.CloudProvider, bucketName string, region string) (Bucket, error) {
	switch provider {
	case schema.CloudProviderAWS:
		return NewS3Bucket(ctx, bucketName, region)
	case schema.CloudProviderGCP:
		return NewGCPBucket(ctx, bucketName)
	default:
		return nil, fmt.Errorf("unspported bucket provider: %s", provider)
	}
}
