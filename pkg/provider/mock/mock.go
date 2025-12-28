package mock

import (
	"context"
	"fmt"
	"sync"

	"github.com/turong-dev/multicloud/pkg/provider"
)

// Compile-time check that MockProvider implements provider.Provider
var _ provider.Provider = (*MockProvider)(nil)

type MockProvider struct {
	name      string
	networks  map[string]*MockNetwork
	instances map[string]*MockInstance
	mu        sync.RWMutex

	// Simulation options
	createDelay bool // Simulate slow operations
}

func NewMockProvider(name string) *MockProvider {
	return &MockProvider{
		name:      name,
		networks:  make(map[string]*MockNetwork),
		instances: make(map[string]*MockInstance),
	}
}

func (p *MockProvider) Name() string {
	return p.name
}

func (p *MockProvider) Ping(ctx context.Context) error {
	// Mock provider is always available
	return nil
}

// CreateNetwork simulates network creation
func (p *MockProvider) CreateNetwork(ctx context.Context, spec provider.NetworkSpec) (provider.Network, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if _, exists := p.networks[spec.Name]; exists {
		return nil, fmt.Errorf("network %s already exists", spec.Name)
	}

	cidr := "10.0.0.0/16"
	if c, ok := spec.Config["cidr"].(string); ok {
		cidr = c
	}

	network := &MockNetwork{
		id:       fmt.Sprintf("mock-net-%s", spec.Name),
		name:     spec.Name,
		cidr:     cidr,
		subnetID: fmt.Sprintf("mock-subnet-%s", spec.Name),
		provider: p.name,
	}

	p.networks[spec.Name] = network
	fmt.Printf("✓ Mock network %s created (CIDR: %s)\n", spec.Name, cidr)

	return network, nil
}

func (p *MockProvider) GetNetwork(ctx context.Context, name string) (provider.Network, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	network, ok := p.networks[name]
	if !ok {
		return nil, fmt.Errorf("network %s not found", name)
	}

	return network, nil
}

func (p *MockProvider) ListNetworks(ctx context.Context) ([]provider.Network, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var networks []provider.Network
	for _, net := range p.networks {
		networks = append(networks, net)
	}

	return networks, nil
}

func (p *MockProvider) DeleteNetwork(ctx context.Context, name string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if _, ok := p.networks[name]; !ok {
		return fmt.Errorf("network %s not found", name)
	}

	delete(p.networks, name)
	fmt.Printf("✓ Mock network %s deleted\n", name)

	return nil
}

// CreateCompute simulates instance creation
func (p *MockProvider) CreateCompute(ctx context.Context, spec provider.ComputeSpec) (provider.Resource, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Verify network exists
	if _, ok := p.networks[spec.NetworkName]; !ok {
		return nil, fmt.Errorf("network %s not found", spec.NetworkName)
	}

	if _, exists := p.instances[spec.Name]; exists {
		return nil, fmt.Errorf("instance %s already exists", spec.Name)
	}

	// Generate fake IPs
	instanceCount := len(p.instances)
	publicIP := fmt.Sprintf("203.0.113.%d", 10+instanceCount)
	privateIP := fmt.Sprintf("10.0.1.%d", 10+instanceCount)

	instance := &MockInstance{
		id:          fmt.Sprintf("mock-vm-%s", spec.Name),
		name:        spec.Name,
		publicIP:    publicIP,
		privateIP:   privateIP,
		state:       "running",
		networkName: spec.NetworkName,
		provider:    p.name,
	}

	p.instances[spec.Name] = instance
	fmt.Printf("✓ Mock instance %s created (IP: %s)\n", spec.Name, publicIP)

	return instance, nil
}

func (p *MockProvider) GetCompute(ctx context.Context, name string) (provider.Resource, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	instance, ok := p.instances[name]
	if !ok {
		return nil, fmt.Errorf("instance %s not found", name)
	}

	return instance, nil
}

func (p *MockProvider) ListCompute(ctx context.Context) ([]provider.Resource, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var instances []provider.Resource
	for _, inst := range p.instances {
		instances = append(instances, inst)
	}

	return instances, nil
}

func (p *MockProvider) DeleteCompute(ctx context.Context, name string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if _, ok := p.instances[name]; !ok {
		return fmt.Errorf("instance %s not found", name)
	}

	delete(p.instances, name)
	fmt.Printf("✓ Mock instance %s deleted\n", name)

	return nil
}

// EnableSlowMode simulates network delays for testing
func (p *MockProvider) EnableSlowMode() {
	p.createDelay = true
}
