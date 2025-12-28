package provider

import (
	"context"
)

// ResourceType categorizes resources
type ResourceType int

const (
	ResourceTypeVM ResourceType = iota
	ResourceTypeContainer
	ResourceTypeFunction
	ResourceTypeDatabase
	ResourceTypeStorage
	ResourceTypeNetwork
)

// ResourceStatus represents resource state
type ResourceStatus int

const (
	ResourceStatusUnknown ResourceStatus = iota
	ResourceStatusPending
	ResourceStatusRunning
	ResourceStatusStopped
	ResourceStatusError
)

// Provider is the core interface all providers must implement
type Provider interface {
	// Identity
	Name() string // "oracle", "gcp", "fly", "mock", etc.

	// Network operations (MVP-critical!)
	CreateNetwork(ctx context.Context, spec NetworkSpec) (Network, error)
	GetNetwork(ctx context.Context, name string) (Network, error)
	ListNetworks(ctx context.Context) ([]Network, error)
	DeleteNetwork(ctx context.Context, name string) error

	// Compute operations (references network by name)
	CreateCompute(ctx context.Context, spec ComputeSpec) (Resource, error)
	GetCompute(ctx context.Context, name string) (Resource, error)
	ListCompute(ctx context.Context) ([]Resource, error)
	DeleteCompute(ctx context.Context, name string) error

	// Health check
	Ping(ctx context.Context) error
}

// NetworkSpec defines desired network configuration
type NetworkSpec struct {
	Name     string
	Provider string
	Config   map[string]interface{}
}

// Network represents a cloud network (VPC, VCN, etc.)
type Network interface {
	ID() string
	Name() string
	Provider() string
	CIDR() string
	SubnetID() string // For creating VMs in this network
	Metadata() map[string]interface{}
}

// ComputeSpec defines desired compute configuration
type ComputeSpec struct {
	Name        string
	Provider    string
	Type        string
	NetworkName string // Which network to use
	Config      map[string]interface{}
}

// Resource represents any managed compute resource
type Resource interface {
	ID() string
	Name() string
	Type() ResourceType
	Status() ResourceStatus
	Provider() string
	NetworkName() string
	Metadata() map[string]interface{}
}

// Filter for querying resources
type Filter struct {
	Key   string
	Value interface{}
}
