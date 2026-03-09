package registry

import "errors"

type Registry interface {
	DeployContainer() error
	DeployFunction() error
}

func NewRegistry(provider string) (Registry, error) {
	switch provider {
	case "aws":
		return &AwsRegistry{}, nil
	default:
		return nil, errors.New("unsupported provider")
	}
}
