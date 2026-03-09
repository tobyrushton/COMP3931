package registry

type AwsRegistry struct{}

func (r *AwsRegistry) DeployContainer() error {
	return nil
}

func (r *AwsRegistry) DeployFunction() error {
	return nil
}

var _ Registry = &AwsRegistry{}
