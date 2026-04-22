package bucket

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Bucket struct {
	client     *s3.Client
	bucketName string
}

func NewS3Bucket(ctx context.Context, bucketName string, region string) (*S3Bucket, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(cfg)

	return &S3Bucket{
		client:     client,
		bucketName: bucketName,
	}, nil
}

func (b *S3Bucket) GetOutput(ctx context.Context, key string) (map[string]any, error) {
	res, err := b.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(b.bucketName),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	var result map[string]any
	err = json.NewDecoder(res.Body).Decode(&result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (b *S3Bucket) Put(ctx context.Context, key string, data *bytes.Buffer) error {
	_, err := b.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(b.bucketName),
		Key:         aws.String(key),
		Body:        bytes.NewReader(data.Bytes()),
		ContentType: aws.String("application/x-ndjson"),
	})
	return err
}

func (b *S3Bucket) GetInvokations(ctx context.Context, stackName string) ([]string, error) {
	timestamps := make([]string, 0)

	p := fmt.Sprintf("%s/logs/", stackName)
	paginator := s3.NewListObjectsV2Paginator(b.client, &s3.ListObjectsV2Input{
		Bucket:    &b.bucketName,
		Prefix:    aws.String(p),
		Delimiter: aws.String("/"),
	})

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, prefix := range page.CommonPrefixes {
			fullPrefix := *prefix.Prefix
			timestamp := fullPrefix[len(p) : len(fullPrefix)-1]
			timestamps = append(timestamps, timestamp)
		}
	}
	return timestamps, nil
}

func (b *S3Bucket) GetLogs(ctx context.Context, stackName, timestamp string) ([]map[string]any, error) {
	p := fmt.Sprintf("%s/logs/%s/", stackName, timestamp)
	paginator := s3.NewListObjectsV2Paginator(b.client, &s3.ListObjectsV2Input{
		Bucket:    &b.bucketName,
		Prefix:    aws.String(p),
		Delimiter: aws.String("/"),
	})

	logs := make([]map[string]any, 0)

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, obj := range page.Contents {
			res, err := b.client.GetObject(ctx, &s3.GetObjectInput{
				Bucket: aws.String(b.bucketName),
				Key:    obj.Key,
			})
			if err != nil {
				return nil, err
			}
			defer res.Body.Close()

			entries, err := decodeJsonl(res.Body)
			if err != nil {
				return nil, err
			}

			logs = append(logs, entries...)
		}
	}

	return logs, nil
}

func (b *S3Bucket) Close() error {
	return nil
}
