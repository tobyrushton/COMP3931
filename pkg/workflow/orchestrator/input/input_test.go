package input

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/pkg/schema"
)

func TestNewBucket(t *testing.T) {
	exports := map[string]any{
		"my_bucket": "test-bucket",
	}
	cloud := schema.CloudProviderAWS
	region := "eu-west-2"

	bucket, err := NewBucket(exports, cloud, region)
	assert.NoError(t, err)
	assert.Equal(t, "test-bucket", bucket.Name)
	assert.Equal(t, "eu-west-2", bucket.Region)
	assert.Equal(t, schema.CloudProviderAWS, bucket.Platform)
}

func TestNewBucketNoBucketName(t *testing.T) {
	exports := map[string]any{
		"other-resource": "other-resource-arn",
	}
	cloud := schema.CloudProviderAWS
	region := "eu-west-2"

	bucket, err := NewBucket(exports, cloud, region)
	assert.Error(t, err)
	assert.Nil(t, bucket)
	assert.Contains(t, err.Error(), "bucket name not found in output map")
}
