package manager

import (
	"context"
	"fmt"

	"github.com/turong-dev/multicloud/pkg/config"
	"github.com/turong-dev/multicloud/pkg/provider"
	"github.com/turong-dev/multicloud/pkg/provider/mock"
	"github.com/turong-dev/multicloud/pkg/spec"
)

type Manager struct {
	registry *provider.Registry
	config   *config.Config
}

func New(cfg *config.Config) (*Manager, error) {
	registry := provider.NewRegistry()

	// Always register mock provider (no credentials needed)
	if mockCfg, ok := cfg.Providers["mock"]; ok && mockCfg.Enabled {
		registry.Register(mock.NewMockProvider("mock"))
	}

	// TODO: Initialize Pulumi backend and Oracle provider when needed in Phase 1

	return &Manager{
		registry: registry,
		config:   cfg,
	}, nil
}

// Apply creates infrastructure in layers: networks first, then compute
func (m *Manager) Apply(ctx context.Context, infra *spec.Infrastructure) error {
	fmt.Printf("Applying infrastructure: %s\n", infra.Metadata.Name)

	// Phase 1: Create all networks
	fmt.Println("\n=== Creating Networks ===")
	for _, netDef := range infra.Spec.Networks {
		prov, err := m.registry.Get(netDef.Provider)
		if err != nil {
			return fmt.Errorf("provider %s not found: %w", netDef.Provider, err)
		}

		netSpec := provider.NetworkSpec{
			Name:     netDef.Name,
			Provider: netDef.Provider,
			Config:   netDef.Config,
		}

		_, err = prov.CreateNetwork(ctx, netSpec)
		if err != nil {
			return fmt.Errorf("failed to create network %s: %w", netDef.Name, err)
		}
	}

	// Phase 2: Create all compute resources
	fmt.Println("\n=== Creating Compute Resources ===")
	for _, compDef := range infra.Spec.Compute {
		prov, err := m.registry.Get(compDef.Provider)
		if err != nil {
			return fmt.Errorf("provider %s not found: %w", compDef.Provider, err)
		}

		compSpec := provider.ComputeSpec{
			Name:        compDef.Name,
			Provider:    compDef.Provider,
			Type:        compDef.Type,
			NetworkName: compDef.Network,
			Config:      compDef.Config,
		}

		_, err = prov.CreateCompute(ctx, compSpec)
		if err != nil {
			return fmt.Errorf("failed to create compute %s: %w", compDef.Name, err)
		}
	}

	fmt.Println("\n✓ Infrastructure applied successfully")
	return nil
}

func (m *Manager) ListNetworks(ctx context.Context) ([]provider.Network, error) {
	var allNetworks []provider.Network

	for _, p := range m.registry.All() {
		networks, err := p.ListNetworks(ctx)
		if err != nil {
			return nil, err
		}
		allNetworks = append(allNetworks, networks...)
	}

	return allNetworks, nil
}

func (m *Manager) ListCompute(ctx context.Context) ([]provider.Resource, error) {
	var allCompute []provider.Resource

	for _, p := range m.registry.All() {
		compute, err := p.ListCompute(ctx)
		if err != nil {
			return nil, err
		}
		allCompute = append(allCompute, compute...)
	}

	return allCompute, nil
}

func (m *Manager) Destroy(ctx context.Context) error {
	fmt.Println("Destroying all infrastructure...")

	// Destroy compute resources first (reverse order)
	compute, err := m.ListCompute(ctx)
	if err != nil {
		return err
	}

	for _, res := range compute {
		p, err := m.registry.Get(res.Provider())
		if err != nil {
			return err
		}

		if err := p.DeleteCompute(ctx, res.Name()); err != nil {
			return err
		}
	}

	// Then destroy networks
	networks, err := m.ListNetworks(ctx)
	if err != nil {
		return err
	}

	for _, net := range networks {
		p, err := m.registry.Get(net.Provider())
		if err != nil {
			return err
		}

		if err := p.DeleteNetwork(ctx, net.Name()); err != nil {
			return err
		}
	}

	fmt.Println("✓ Infrastructure destroyed")
	return nil
}
