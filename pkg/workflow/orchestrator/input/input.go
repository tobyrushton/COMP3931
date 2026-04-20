package input

import (
	"fmt"
	"strings"

	"github.com/tobyrushton/COMP3931/pkg/schema"
)

type Bucket struct {
	Name     string               `json:"name"`
	Region   string               `json:"region"`
	Platform schema.CloudProvider `json:"platform"`
}

func NewBucket(exports map[string]any, cloud schema.CloudProvider, region string) (*Bucket, error) {
	bucketName := ""
	for key, val := range exports {
		if strings.Contains(key, "bucket") {
			bucketName = val.(string)
			break
		}
	}

	if bucketName == "" {
		return nil, fmt.Errorf("bucket name not found in output map")
	}
	return &Bucket{
		Name:     bucketName,
		Region:   region,
		Platform: cloud,
	}, nil
}
