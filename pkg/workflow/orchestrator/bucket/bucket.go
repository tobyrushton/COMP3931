package bucket

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/tobyrushton/COMP3931/pkg/schema"
)

//go:generate go tool counterfeiter -generate

//counterfeiter:generate -o ../../../../tests/fakes/bucket.go . Bucket
type Bucket interface {
	GetOutput(context.Context, string) (map[string]any, error)
	Close() error
	Put(context.Context, string, *bytes.Buffer) error
	GetInvokations(context.Context, string) ([]string, error)
	GetLogs(ctx context.Context, stackName, timestamp string) ([]map[string]any, error)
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

func decodeJsonl(data io.ReadCloser) ([]map[string]any, error) {
	var results []map[string]any
	dec := json.NewDecoder(data)
	for {
		entry := make(map[string]any)
		err := dec.Decode(&entry)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		results = append(results, entry)
	}
	return results, nil
}
