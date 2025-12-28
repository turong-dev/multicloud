package mock

import "github.com/turong-dev/multicloud/pkg/provider"

// Compile-time check that MockInstance implements provider.Resource
var _ provider.Resource = (*MockInstance)(nil)

type MockInstance struct {
	id          string
	name        string
	publicIP    string
	privateIP   string
	state       string
	networkName string
	provider    string
}

func (i *MockInstance) ID() string {
	return i.id
}

func (i *MockInstance) Name() string {
	return i.name
}

func (i *MockInstance) Type() provider.ResourceType {
	return provider.ResourceTypeVM
}

func (i *MockInstance) Status() provider.ResourceStatus {
	if i.state == "running" {
		return provider.ResourceStatusRunning
	}
	return provider.ResourceStatusStopped
}

func (i *MockInstance) Provider() string {
	return i.provider
}

func (i *MockInstance) NetworkName() string {
	return i.networkName
}

func (i *MockInstance) Metadata() map[string]interface{} {
	return map[string]interface{}{
		"public_ip":  i.publicIP,
		"private_ip": i.privateIP,
		"state":      i.state,
		"network":    i.networkName,
	}
}

// PublicIP returns the public IP address for SSH access
func (i *MockInstance) PublicIP() string {
	return i.publicIP
}
