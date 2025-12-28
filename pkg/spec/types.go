package spec

// Infrastructure represents the complete infrastructure definition
type Infrastructure struct {
	APIVersion string             `yaml:"apiVersion"`
	Kind       string             `yaml:"kind"`
	Metadata   Metadata           `yaml:"metadata"`
	Spec       InfrastructureSpec `yaml:"spec"`
}

type Metadata struct {
	Name   string            `yaml:"name"`
	Labels map[string]string `yaml:"labels,omitempty"`
}

// InfrastructureSpec has TWO layers: networks and compute
type InfrastructureSpec struct {
	Networks []NetworkDefinition `yaml:"networks"`
	Compute  []ComputeDefinition `yaml:"compute"`
}

type NetworkDefinition struct {
	Name     string                 `yaml:"name"`
	Provider string                 `yaml:"provider"`
	Config   map[string]interface{} `yaml:"config"`
}

type ComputeDefinition struct {
	Name     string                 `yaml:"name"`
	Provider string                 `yaml:"provider"`
	Type     string                 `yaml:"type"`
	Network  string                 `yaml:"network"` // References network by name
	Config   map[string]interface{} `yaml:"config"`
}
