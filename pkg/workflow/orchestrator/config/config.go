package config

import "github.com/tobyrushton/COMP3931/pkg/schema"

type Config struct {
	ProjectName string
	StackName   string
	Bucket      BucketConfig
}

type BucketConfig struct {
	BucketName   string
	BucketRegion string
	BucketType   schema.CloudProvider
}
