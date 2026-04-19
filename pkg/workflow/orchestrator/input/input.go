package input

import (
	"github.com/tobyrushton/COMP3931/pkg/schema"
)

type Bucket struct {
	Name     string               `json:"name"`
	Region   string               `json:"region"`
	Platform schema.CloudProvider `json:"platform"`
}
