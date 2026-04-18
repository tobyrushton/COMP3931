package config

type Config struct {
	ProjectName string
	StackName   string
	Bucket      BucketConfig
}

type BucketConfig struct {
	BucketName   string
	BucketRegion string
}
