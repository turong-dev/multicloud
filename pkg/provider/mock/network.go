package mock

import "github.com/turong-dev/multicloud/pkg/provider"

// Compile-time check that MockNetwork implements provider.Network
var _ provider.Network = (*MockNetwork)(nil)

type MockNetwork struct {
	id       string
	name     string
	cidr     string
	subnetID string
	provider string
}

func (n *MockNetwork) ID() string {
	return n.id
}

func (n *MockNetwork) Name() string {
	return n.name
}

func (n *MockNetwork) Provider() string {
	return n.provider
}

func (n *MockNetwork) CIDR() string {
	return n.cidr
}

func (n *MockNetwork) SubnetID() string {
	return n.subnetID
}

func (n *MockNetwork) Metadata() map[string]interface{} {
	return map[string]interface{}{
		"cidr":      n.cidr,
		"subnet_id": n.subnetID,
	}
}
