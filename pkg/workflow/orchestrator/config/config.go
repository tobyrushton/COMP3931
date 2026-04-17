package config

type Config struct {
	Bucket BucketConfig
}

type BucketConfig struct {
	BucketName   string
	BucketRegion string
}
