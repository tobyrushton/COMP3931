package bucket

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"cloud.google.com/go/storage"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

type GCPBucket struct {
	client     *storage.Client
	bucketName string
}

func NewGCPBucket(ctx context.Context, bucketName string) (*GCPBucket, error) {
	opts := make([]option.ClientOption, 0)
	if key := os.Getenv("GOOGLE_CREDENTIALS"); key != "" {
		keyJson, err := base64.StdEncoding.DecodeString(os.Getenv("GOOGLE_CREDENTIALS"))
		if err != nil {
			return nil, err
		}
		opts = append(opts, option.WithAuthCredentialsJSON(option.ServiceAccount, keyJson))
	}

	client, err := storage.NewClient(ctx, opts...)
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

func (b *GCPBucket) Put(ctx context.Context, key string, data *bytes.Buffer) error {
	w := b.client.Bucket(b.bucketName).Object(key).NewWriter(ctx)
	w.ContentType = "application/x-ndjson"
	defer w.Close()

	_, err := io.Copy(w, bytes.NewReader(data.Bytes()))
	if err != nil {
		return err
	}

	return nil
}

func (b *GCPBucket) GetInvokations(ctx context.Context, stackName string) ([]string, error) {
	timestamps := make([]string, 0)

	p := fmt.Sprintf("%s/logs/", stackName)
	it := b.client.Bucket(b.bucketName).Objects(ctx, &storage.Query{
		Prefix:    p,
		Delimiter: "/",
	})

	for {
		objAttrs, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		timestamp := objAttrs.Prefix[len(p) : len(objAttrs.Prefix)-1]
		timestamps = append(timestamps, timestamp)
	}

	return timestamps, nil
}

func (b *GCPBucket) GetLogs(ctx context.Context, stackName, timestamp string) ([]map[string]any, error) {
	p := fmt.Sprintf("%s/logs/%s/", stackName, timestamp)
	it := b.client.Bucket(b.bucketName).Objects(ctx, &storage.Query{
		Prefix:    p,
		Delimiter: "/",
	})

	logs := make([]map[string]any, 0)

	for {
		objAttrs, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		reader, err := b.client.Bucket(b.bucketName).Object(objAttrs.Name).NewReader(ctx)
		if err != nil {
			return nil, err
		}
		defer reader.Close()

		entries, err := decodeJsonl(reader)
		if err != nil {
			return nil, err
		}

		logs = append(logs, entries...)
	}

	return logs, nil
}

func (b *GCPBucket) Close() error {
	return b.client.Close()
}
