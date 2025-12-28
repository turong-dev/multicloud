package spec

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func Parse(filepath string) (*Infrastructure, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var infra Infrastructure
	if err := yaml.Unmarshal(data, &infra); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	if err := infra.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	return &infra, nil
}

func (i *Infrastructure) Validate() error {
	if i.APIVersion != "multicloud/v1" {
		return fmt.Errorf("unsupported API version: %s", i.APIVersion)
	}

	if i.Kind != "Infrastructure" {
		return fmt.Errorf("unsupported kind: %s", i.Kind)
	}

	if i.Metadata.Name == "" {
		return fmt.Errorf("metadata.name is required")
	}

	// Validate networks
	networkNames := make(map[string]bool)
	for _, net := range i.Spec.Networks {
		if net.Name == "" {
			return fmt.Errorf("network name is required")
		}
		if networkNames[net.Name] {
			return fmt.Errorf("duplicate network name: %s", net.Name)
		}
		networkNames[net.Name] = true

		if net.Provider == "" {
			return fmt.Errorf("network %s: provider is required", net.Name)
		}
	}

	// Validate compute resources
	for _, comp := range i.Spec.Compute {
		if comp.Name == "" {
			return fmt.Errorf("compute resource name is required")
		}

		if comp.Provider == "" {
			return fmt.Errorf("compute %s: provider is required", comp.Name)
		}

		if comp.Network == "" {
			return fmt.Errorf("compute %s: network is required", comp.Name)
		}

		// Verify referenced network exists
		if !networkNames[comp.Network] {
			return fmt.Errorf("compute %s: network %s not found", comp.Name, comp.Network)
		}
	}

	return nil
}
