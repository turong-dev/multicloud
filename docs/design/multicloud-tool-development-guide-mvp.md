# Multi-Cloud Management Tool - MVP Development Guide

## Project Overview

This guide will walk you through building a multi-cloud infrastructure management tool in Go that uses Pulumi Automation API to provision and manage resources. The tool provides a unified CLI for creating, managing, and operating infrastructure across multiple cloud providers.

**What You'll Build:**

A CLI tool that lets you:
```bash
# Define infrastructure with network layer
multicloud apply infrastructure.yaml    # Creates networks + VMs
multicloud resources list               # View all resources  
multicloud exec oracle-cp "uptime"      # Execute commands
multicloud destroy oracle-net           # Tear down resources
```

**Core MVP Principles:**
- Network layer is fundamental (multiple VMs share networks)
- Learn by building incrementally
- Each phase produces a working tool
- Pulumi handles the heavy lifting (state, dependencies, cloud APIs)
- Focus on getting one thing working before adding complexity

**Why Pulumi Automation API:**
- Handles cloud API complexity and state management
- Resolves dependencies automatically
- Supports rollback on failures
- Easy to add new cloud providers
- Production-grade and battle-tested

**Your tool focuses on:**
- Custom infrastructure definition format (YAML)
- Multi-cloud orchestration with network layer
- Operational workflows (SSH, monitoring, health checks)
- WireGuard mesh networking across clouds
- Kubernetes (K3s) cluster management

## Prerequisites

- Go 1.21+ installed
- Pulumi CLI installed (`curl -fsSL https://get.pulumi.com | sh` or `brew install pulumi`)
- Basic familiarity with Go, Kubernetes, and cloud platforms
- Oracle Cloud free tier account with compartment ID
- SSH key pair (`ssh-keygen -t rsa -b 4096` if you don't have one)
- $HOME/.ssh/id_rsa.pub should exist

## Project Structure

```
multicloud/
├── cmd/
│   ├── root.go           # Root CLI command
│   ├── apply.go          # Create/update infrastructure
│   ├── destroy.go        # Destroy resources
│   ├── resources.go      # Resource listing/inspection
│   ├── exec.go           # Remote command execution
│   └── version.go        # Version command
├── pkg/
│   ├── config/
│   │   └── config.go     # Tool configuration
│   ├── spec/
│   │   ├── parser.go     # Parse infrastructure.yaml
│   │   └── types.go      # Infrastructure spec types
│   ├── provider/
│   │   ├── provider.go   # Provider interface
│   │   ├── registry.go   # Provider registry
│   │   ├── pulumi/
│   │   │   └── backend.go # Pulumi Automation API wrapper
│   │   └── oracle/
│   │       ├── oracle.go    # Oracle provider
│   │       ├── network.go   # Network type
│   │       └── instance.go  # Instance type
│   ├── manager/
│   │   └── manager.go    # Multi-provider orchestration
│   └── ssh/
│       └── ssh.go        # SSH utilities
├── infrastructure.yaml   # User's infrastructure definition
├── .multicloud/
│   └── config.yaml       # Tool configuration
├── go.mod
├── go.sum
└── README.md
```

---

## Phase 0.5: Mock Provider for Testing Framework

**Goal:** Build a simple in-memory provider to test the framework without cloud APIs or credentials.

**Why Mock Provider First:**
- Test manager orchestration logic
- Validate spec parser
- Debug CLI commands  
- No waiting for API calls
- No cloud credentials needed
- Foundation for writing tests

**What You'll Achieve:**
- Create infrastructure with mock provider
- List mock networks and compute
- Verify layered apply works (networks → compute)
- Destroy mock resources
- Validate your architecture before cloud complexity

**Key Concept:** A provider doesn't have to talk to real cloud APIs. It just needs to implement the interface.

### Step 0.5.1: Mock Network Type

**Learning Focus:** Implementing interfaces with simple in-memory storage

**Tasks:**

1. Create `pkg/provider/mock/network.go`:

```go
package mock

import "github.com/yourusername/multicloud/pkg/provider"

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
```

### Step 0.5.2: Mock Instance Type

**Tasks:**

1. Create `pkg/provider/mock/instance.go`:

```go
package mock

import "github.com/yourusername/multicloud/pkg/provider"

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

// Implement SSHCapable for testing SSH commands
func (i *MockInstance) PublicIP() string {
    return i.publicIP
}
```

### Step 0.5.3: Mock Provider Implementation

**Learning Focus:** In-memory state management, simulating cloud operations

**Tasks:**

1. Create `pkg/provider/mock/mock.go`:

```go
package mock

import (
    "context"
    "fmt"
    "sync"
    
    "github.com/yourusername/multicloud/pkg/provider"
)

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
```

**Questions for Claude Code:**
- "Why use sync.RWMutex instead of regular Mutex?"
- "How does this provider simulate cloud behavior without actual APIs?"
- "What would happen if we tried to create an instance before its network?"

### Step 0.5.4: Register Mock Provider

**Tasks:**

1. Update `pkg/manager/manager.go` to register mock provider:

```go
func New(cfg *config.Config) (*Manager, error) {
    registry := provider.NewRegistry()
    
    // Always register mock provider (no credentials needed)
    registry.Register(mock.NewMockProvider("mock"))
    
    // Initialize Pulumi backend only if cloud providers enabled
    var pulumiBackend *pulumibackend.Backend
    
    if oracleCfg, ok := cfg.Providers["oracle"]; ok && oracleCfg.Enabled {
        if pulumiBackend == nil {
            ctx := context.Background()
            backend, err := pulumibackend.NewBackend(
                ctx,
                cfg.Pulumi.ProjectName,
                cfg.Pulumi.Stack,
            )
            if err != nil {
                return nil, fmt.Errorf("failed to initialize pulumi backend: %w", err)
            }
            pulumiBackend = backend
        }
        
        compartment := oracleCfg.Settings["compartment"].(string)
        region := oracleCfg.Settings["region"].(string)
        registry.Register(oracle.NewOracleProvider(pulumiBackend, compartment, region))
    }
    
    return &Manager{
        registry: registry,
        config:   cfg,
    }, nil
}
```

### Step 0.5.5: Test Mock Provider

**Tasks:**

1. Create `infrastructure-test.yaml`:

```yaml
apiVersion: multicloud/v1
kind: Infrastructure
metadata:
  name: test-setup
  
spec:
  networks:
    - name: test-net
      provider: mock
      config:
        cidr: 10.0.0.0/16
        
  compute:
    - name: test-cp
      provider: mock
      type: vm
      network: test-net
      
    - name: test-worker-1
      provider: mock
      type: vm
      network: test-net
      
    - name: test-worker-2
      provider: mock
      type: vm
      network: test-net
```

2. Build and test:

```bash
go build -o multicloud

# Test with mock provider (instant, no cloud needed!)
./multicloud apply infrastructure-test.yaml
```

**Expected output:**
```
Applying infrastructure: test-setup

=== Creating Networks ===
✓ Mock network test-net created (CIDR: 10.0.0.0/16)

=== Creating Compute Resources ===
✓ Mock instance test-cp created (IP: 203.0.113.10)
✓ Mock instance test-worker-1 created (IP: 203.0.113.11)
✓ Mock instance test-worker-2 created (IP: 203.0.113.12)

✓ Infrastructure applied successfully
```

3. List resources:

```bash
./multicloud resources list
```

**Expected output:**
```
=== Networks ===
NAME                 PROVIDER        CIDR           
---------------------------------------------------
test-net             mock            10.0.0.0/16    

=== Compute ===
NAME                 PROVIDER        NETWORK         PUBLIC IP      
----------------------------------------------------------------------
test-cp              mock            test-net        203.0.113.10
test-worker-1        mock            test-net        203.0.113.11
test-worker-2        mock            test-net        203.0.113.12
```

4. Destroy:

```bash
./multicloud destroy
```

**Expected output:**
```
Destroying all infrastructure...
✓ Mock instance test-cp deleted
✓ Mock instance test-worker-1 deleted
✓ Mock instance test-worker-2 deleted
✓ Mock network test-net deleted
✓ Infrastructure destroyed
```

### Checkpoint Questions for Phase 0.5:

✅ Can you create mock infrastructure without any cloud credentials?
✅ Does layered apply work (networks created before compute)?
✅ Can you list resources?
✅ Does the manager orchestrate correctly?
✅ Can you destroy cleanly?
✅ Do you understand how providers implement the interface?

**Why This Matters:**
- You've validated your entire architecture without touching a cloud API
- You can iterate quickly on CLI, manager, spec parser
- You have a reference for how simple a provider can be
- You're ready to tackle real cloud providers (Oracle, GCP)

---

## Phase 1: Foundation with Network Layer

**Goal:** Build the core architecture with network layer as a first-class concept. Create Oracle VCN + subnet, then VMs that use that network.

**Why Networks First:**
- Multiple VMs need to share the same network (K3s cluster)
- Creating VCN for each VM is wasteful and causes conflicts
- Network layer is fundamental, not optional
- Oracle free tier allows 2 VCNs - must reuse them

**What You'll Achieve:**
- Define infrastructure with separate network and compute layers
- Create Oracle VCN with subnet, security lists
- Create multiple VMs on the same network
- List and inspect networks and compute separately
- Destroy everything cleanly

**Key Concept:** Infrastructure has layers. Networks are created first and referenced by compute resources.

### Step 1.1: Project Setup and Core Types

**Learning Focus:** Go project structure, layered infrastructure model

**Tasks:**

1. Initialize Go module:
```bash
mkdir multicloud
cd multicloud
go mod init github.com/yourusername/multicloud
```

2. Install dependencies:
```bash
go get github.com/spf13/cobra@latest
go get github.com/spf13/viper@latest
go get github.com/pulumi/pulumi/sdk/v3/go/auto@latest
go get github.com/pulumi/pulumi/sdk/v3/go/pulumi@latest
go get github.com/pulumi/pulumi-oci/sdk/go/oci@latest
go get gopkg.in/yaml.v3@latest
go get golang.org/x/crypto/ssh@latest
```

3. Create `pkg/provider/provider.go`:

```go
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
    Name() string  // "oracle", "gcp", "fly", etc.
    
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
```

**Questions to explore with Claude Code:**
- "Why separate Network and Resource interfaces?"
- "Why does ComputeSpec reference network by name instead of ID?"
- "How does the provider know which network belongs to which compute?"
- "What operations might future providers need beyond network and compute?"

### Step 1.2: Infrastructure Spec Types

**Learning Focus:** YAML parsing, layered infrastructure model

**Tasks:**

1. Create `pkg/spec/types.go`:

```go
package spec

// Infrastructure represents the complete infrastructure definition
type Infrastructure struct {
    APIVersion string       `yaml:"apiVersion"`
    Kind       string       `yaml:"kind"`
    Metadata   Metadata     `yaml:"metadata"`
    Spec       InfrastructureSpec `yaml:"spec"`
}

type Metadata struct {
    Name        string            `yaml:"name"`
    Labels      map[string]string `yaml:"labels,omitempty"`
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
    Name    string                 `yaml:"name"`
    Provider string                 `yaml:"provider"`
    Type    string                 `yaml:"type"`
    Network string                 `yaml:"network"` // References network by name
    Config  map[string]interface{} `yaml:"config"`
}
```

2. Create `pkg/spec/parser.go`:

```go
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
```

3. Create example `infrastructure.yaml`:

```yaml
apiVersion: multicloud/v1
kind: Infrastructure
metadata:
  name: my-k3s-cluster
  labels:
    environment: development
    
spec:
  # Layer 1: Networks (created first)
  networks:
    - name: oracle-net
      provider: oracle
      config:
        cidr: 10.0.0.0/16
        region: uk-london-1
        
  # Layer 2: Compute (references networks)
  compute:
    - name: oracle-cp
      provider: oracle
      type: vm
      network: oracle-net  # Uses the network above
      config:
        shape: VM.Standard.A1.Flex
        ocpus: 2
        memory_gb: 12
        
    - name: oracle-worker-1
      provider: oracle
      type: vm
      network: oracle-net  # Same network as control plane
      config:
        shape: VM.Standard.A1.Flex
        ocpus: 2
        memory_gb: 6
```

**Questions for Claude Code:**
- "Why does Validate check that networks exist before compute references them?"
- "What happens if someone tries to reference a network that doesn't exist?"
- "Could we support multiple networks in one infrastructure file?"

### Step 1.3: Pulumi Backend Abstraction

**Learning Focus:** Pulumi Automation API, programmatic infrastructure

**Tasks:**

1. Create `pkg/provider/pulumi/backend.go`:

```go
package pulumi

import (
    "context"
    "fmt"
    "os"
    
    "github.com/pulumi/pulumi/sdk/v3/go/auto"
    "github.com/pulumi/pulumi/sdk/v3/go/auto/optdestroy"
    "github.com/pulumi/pulumi/sdk/v3/go/auto/optrefresh"
    "github.com/pulumi/pulumi/sdk/v3/go/auto/optup"
    "github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type Backend struct {
    workspace auto.Workspace
    stack     auto.Stack
    stackName string
}

func NewBackend(ctx context.Context, projectName, stackName string) (*Backend, error) {
    // Create a new workspace
    workspace, err := auto.NewLocalWorkspace(ctx,
        auto.Project(auto.Project{
            Name:    auto.ProjectName(projectName),
            Runtime: auto.NewProjectRuntimeInfo("go", nil),
        }),
    )
    if err != nil {
        return nil, fmt.Errorf("failed to create workspace: %w", err)
    }
    
    // Select or create stack
    stack, err := auto.UpsertStack(ctx, stackName, workspace)
    if err != nil {
        return nil, fmt.Errorf("failed to select stack: %w", err)
    }
    
    return &Backend{
        workspace: workspace,
        stack:     stack,
        stackName: stackName,
    }, nil
}

// SetProgram sets the Pulumi program to run
func (b *Backend) SetProgram(program pulumi.RunFunc) {
    b.workspace.SetProgram(program)
}

// Up creates or updates resources
func (b *Backend) Up(ctx context.Context) (auto.UpResult, error) {
    result, err := b.stack.Up(ctx, optup.ProgressStreams(os.Stdout))
    if err != nil {
        return auto.UpResult{}, fmt.Errorf("failed to update stack: %w", err)
    }
    
    return result, nil
}

// Destroy removes all resources
func (b *Backend) Destroy(ctx context.Context) error {
    _, err := b.stack.Destroy(ctx, optdestroy.ProgressStreams(os.Stdout))
    return err
}

// GetOutputs retrieves stack outputs
func (b *Backend) GetOutputs(ctx context.Context) (auto.OutputMap, error) {
    return b.stack.Outputs(ctx)
}

// Refresh updates state from actual infrastructure
func (b *Backend) Refresh(ctx context.Context) error {
    _, err := b.stack.Refresh(ctx, optrefresh.ProgressStreams(os.Stdout))
    return err
}
```

**Questions for Claude Code:**
- "What's the difference between Up and Refresh?"
- "How does Pulumi know what changed between runs?"
- "What happens if Up fails partway through?"

### Step 1.4: Oracle Network Type

**Learning Focus:** Implementing the Network interface

**Tasks:**

1. Create `pkg/provider/oracle/network.go`:

```go
package oracle

import "github.com/yourusername/multicloud/pkg/provider"

type OracleNetwork struct {
    id       string
    name     string
    vcnID    string
    subnetID string
    cidr     string
    provider string
}

func (n *OracleNetwork) ID() string {
    return n.id
}

func (n *OracleNetwork) Name() string {
    return n.name
}

func (n *OracleNetwork) Provider() string {
    return n.provider
}

func (n *OracleNetwork) CIDR() string {
    return n.cidr
}

func (n *OracleNetwork) SubnetID() string {
    return n.subnetID
}

func (n *OracleNetwork) Metadata() map[string]interface{} {
    return map[string]interface{}{
        "vcn_id":    n.vcnID,
        "subnet_id": n.subnetID,
        "cidr":      n.cidr,
    }
}
```

**Questions for Claude Code:**
- "Why do we need both ID and SubnetID?"
- "What's the relationship between VCN and subnet in Oracle Cloud?"

### Step 1.5: Oracle Instance Type

**Learning Focus:** Implementing the Resource interface

**Tasks:**

1. Create `pkg/provider/oracle/instance.go`:

```go
package oracle

import "github.com/yourusername/multicloud/pkg/provider"

type OracleInstance struct {
    id          string
    name        string
    publicIP    string
    privateIP   string
    state       string
    shape       string
    networkName string
    provider    string
}

func (i *OracleInstance) ID() string {
    return i.id
}

func (i *OracleInstance) Name() string {
    return i.name
}

func (i *OracleInstance) Type() provider.ResourceType {
    return provider.ResourceTypeVM
}

func (i *OracleInstance) Status() provider.ResourceStatus {
    switch i.state {
    case "RUNNING":
        return provider.ResourceStatusRunning
    case "STOPPED":
        return provider.ResourceStatusStopped
    case "STARTING", "STOPPING":
        return provider.ResourceStatusPending
    default:
        return provider.ResourceStatusUnknown
    }
}

func (i *OracleInstance) Provider() string {
    return i.provider
}

func (i *OracleInstance) NetworkName() string {
    return i.networkName
}

func (i *OracleInstance) Metadata() map[string]interface{} {
    return map[string]interface{}{
        "public_ip":  i.publicIP,
        "private_ip": i.privateIP,
        "state":      i.state,
        "shape":      i.shape,
        "network":    i.networkName,
    }
}
```

**Questions for Claude Code:**
- "Why store networkName in the instance?"
- "What's the difference between public and private IP?"

### Step 1.6: Oracle Provider Implementation

**Learning Focus:** Pulumi programs for network and compute layers

**Tasks:**

1. Create `pkg/provider/oracle/oracle.go`:

```go
package oracle

import (
    "context"
    "encoding/base64"
    "fmt"
    "os"
    
    "github.com/pulumi/pulumi-oci/sdk/go/oci/core"
    "github.com/pulumi/pulumi/sdk/v3/go/auto"
    "github.com/pulumi/pulumi/sdk/v3/go/pulumi"
    "github.com/yourusername/multicloud/pkg/provider"
    pulumibackend "github.com/yourusername/multicloud/pkg/provider/pulumi"
)

type OracleProvider struct {
    backend     *pulumibackend.Backend
    compartment string
    region      string
}

func NewOracleProvider(backend *pulumibackend.Backend, compartment, region string) *OracleProvider {
    return &OracleProvider{
        backend:     backend,
        compartment: compartment,
        region:      region,
    }
}

func (p *OracleProvider) Name() string {
    return "oracle"
}

func (p *OracleProvider) Ping(ctx context.Context) error {
    _, err := p.backend.GetOutputs(ctx)
    return err
}

// CreateNetwork creates VCN, subnet, IGW, route table, security lists
func (p *OracleProvider) CreateNetwork(ctx context.Context, spec provider.NetworkSpec) (provider.Network, error) {
    program := p.buildNetworkProgram(spec)
    p.backend.SetProgram(program)
    
    fmt.Printf("Creating network %s...\n", spec.Name)
    _, err := p.backend.Up(ctx)
    if err != nil {
        return nil, fmt.Errorf("failed to create network: %w", err)
    }
    
    fmt.Printf("✓ Network %s created\n", spec.Name)
    return p.GetNetwork(ctx, spec.Name)
}

func (p *OracleProvider) buildNetworkProgram(spec provider.NetworkSpec) pulumi.RunFunc {
    return func(ctx *pulumi.Context) error {
        cidr, ok := spec.Config["cidr"].(string)
        if !ok {
            cidr = "10.0.0.0/16" // Default
        }
        
        // Create VCN
        vcn, err := core.NewVcn(ctx, spec.Name+"-vcn", &core.VcnArgs{
            CompartmentId: pulumi.String(p.compartment),
            CidrBlock:     pulumi.String(cidr),
            DisplayName:   pulumi.String(spec.Name),
            DnsLabel:      pulumi.String("multicloud"),
        })
        if err != nil {
            return fmt.Errorf("failed to create VCN: %w", err)
        }
        
        // Create Internet Gateway
        igw, err := core.NewInternetGateway(ctx, spec.Name+"-igw", &core.InternetGatewayArgs{
            CompartmentId: pulumi.String(p.compartment),
            VcnId:         vcn.ID(),
            DisplayName:   pulumi.String(spec.Name + "-igw"),
            Enabled:       pulumi.Bool(true),
        })
        if err != nil {
            return fmt.Errorf("failed to create internet gateway: %w", err)
        }
        
        // Create Route Table
        rt, err := core.NewRouteTable(ctx, spec.Name+"-rt", &core.RouteTableArgs{
            CompartmentId: pulumi.String(p.compartment),
            VcnId:         vcn.ID(),
            DisplayName:   pulumi.String(spec.Name + "-rt"),
            RouteRules: core.RouteTableRouteRuleArray{
                &core.RouteTableRouteRuleArgs{
                    NetworkEntityId: igw.ID(),
                    Destination:     pulumi.String("0.0.0.0/0"),
                    DestinationType: pulumi.String("CIDR_BLOCK"),
                },
            },
        })
        if err != nil {
            return fmt.Errorf("failed to create route table: %w", err)
        }
        
        // Create Security List
        secList, err := core.NewSecurityList(ctx, spec.Name+"-seclist", &core.SecurityListArgs{
            CompartmentId: pulumi.String(p.compartment),
            VcnId:         vcn.ID(),
            DisplayName:   pulumi.String(spec.Name + "-seclist"),
            EgressSecurityRules: core.SecurityListEgressSecurityRuleArray{
                &core.SecurityListEgressSecurityRuleArgs{
                    Protocol:    pulumi.String("all"),
                    Destination: pulumi.String("0.0.0.0/0"),
                },
            },
            IngressSecurityRules: core.SecurityListIngressSecurityRuleArray{
                // SSH
                &core.SecurityListIngressSecurityRuleArgs{
                    Protocol: pulumi.String("6"), // TCP
                    Source:   pulumi.String("0.0.0.0/0"),
                    TcpOptions: &core.SecurityListIngressSecurityRuleTcpOptionsArgs{
                        Min: pulumi.Int(22),
                        Max: pulumi.Int(22),
                    },
                },
                // K3s API
                &core.SecurityListIngressSecurityRuleArgs{
                    Protocol: pulumi.String("6"), // TCP
                    Source:   pulumi.String("0.0.0.0/0"),
                    TcpOptions: &core.SecurityListIngressSecurityRuleTcpOptionsArgs{
                        Min: pulumi.Int(6443),
                        Max: pulumi.Int(6443),
                    },
                },
                // WireGuard
                &core.SecurityListIngressSecurityRuleArgs{
                    Protocol: pulumi.String("17"), // UDP
                    Source:   pulumi.String("0.0.0.0/0"),
                    UdpOptions: &core.SecurityListIngressSecurityRuleUdpOptionsArgs{
                        Min: pulumi.Int(51820),
                        Max: pulumi.Int(51820),
                    },
                },
            },
        })
        if err != nil {
            return fmt.Errorf("failed to create security list: %w", err)
        }
        
        // Create Subnet
        subnet, err := core.NewSubnet(ctx, spec.Name+"-subnet", &core.SubnetArgs{
            CompartmentId:      pulumi.String(p.compartment),
            VcnId:              vcn.ID(),
            CidrBlock:          pulumi.String(cidr),
            DisplayName:        pulumi.String(spec.Name + "-subnet"),
            RouteTableId:       rt.ID(),
            SecurityListIds:    pulumi.StringArray{secList.ID()},
            DnsLabel:           pulumi.String("subnet"),
        })
        if err != nil {
            return fmt.Errorf("failed to create subnet: %w", err)
        }
        
        // Export network details
        ctx.Export("oracle_networks", pulumi.Map{
            spec.Name: pulumi.Map{
                "id":        vcn.ID(),
                "vcn_id":    vcn.ID(),
                "subnet_id": subnet.ID(),
                "cidr":      pulumi.String(cidr),
            },
        })
        
        return nil
    }
}

func (p *OracleProvider) GetNetwork(ctx context.Context, name string) (provider.Network, error) {
    outputs, err := p.backend.GetOutputs(ctx)
    if err != nil {
        return nil, fmt.Errorf("failed to get outputs: %w", err)
    }
    
    networksOutput, ok := outputs["oracle_networks"]
    if !ok {
        return nil, fmt.Errorf("network %s not found", name)
    }
    
    networksMap, ok := networksOutput.Value.(map[string]interface{})
    if !ok {
        return nil, fmt.Errorf("unexpected networks format")
    }
    
    networkData, ok := networksMap[name]
    if !ok {
        return nil, fmt.Errorf("network %s not found", name)
    }
    
    dataMap := networkData.(map[string]interface{})
    
    return &OracleNetwork{
        id:       getString(dataMap, "id"),
        name:     name,
        vcnID:    getString(dataMap, "vcn_id"),
        subnetID: getString(dataMap, "subnet_id"),
        cidr:     getString(dataMap, "cidr"),
        provider: "oracle",
    }, nil
}

func (p *OracleProvider) ListNetworks(ctx context.Context) ([]provider.Network, error) {
    outputs, err := p.backend.GetOutputs(ctx)
    if err != nil {
        return nil, err
    }
    
    networksOutput, ok := outputs["oracle_networks"]
    if !ok {
        return []provider.Network{}, nil
    }
    
    networksMap, ok := networksOutput.Value.(map[string]interface{})
    if !ok {
        return nil, fmt.Errorf("unexpected networks format")
    }
    
    var networks []provider.Network
    for name, data := range networksMap {
        dataMap := data.(map[string]interface{})
        networks = append(networks, &OracleNetwork{
            id:       getString(dataMap, "id"),
            name:     name,
            vcnID:    getString(dataMap, "vcn_id"),
            subnetID: getString(dataMap, "subnet_id"),
            cidr:     getString(dataMap, "cidr"),
            provider: "oracle",
        })
    }
    
    return networks, nil
}

func (p *OracleProvider) DeleteNetwork(ctx context.Context, name string) error {
    // For MVP: Destroy destroys everything
    // Later phases will implement selective deletion
    return p.backend.Destroy(ctx)
}

// CreateCompute creates instance in existing network
func (p *OracleProvider) CreateCompute(ctx context.Context, spec provider.ComputeSpec) (provider.Resource, error) {
    // Get the network first
    network, err := p.GetNetwork(ctx, spec.NetworkName)
    if err != nil {
        return nil, fmt.Errorf("network %s not found: %w", spec.NetworkName, err)
    }
    
    program := p.buildComputeProgram(spec, network)
    p.backend.SetProgram(program)
    
    fmt.Printf("Creating compute %s...\n", spec.Name)
    _, err = p.backend.Up(ctx)
    if err != nil {
        return nil, fmt.Errorf("failed to create compute: %w", err)
    }
    
    fmt.Printf("✓ Compute %s created\n", spec.Name)
    return p.GetCompute(ctx, spec.Name)
}

func (p *OracleProvider) buildComputeProgram(spec provider.ComputeSpec, network provider.Network) pulumi.RunFunc {
    return func(ctx *pulumi.Context) error {
        // Hardcode free tier defaults, allow override
        shape := "VM.Standard.A1.Flex"
        ocpus := 2.0
        memoryGB := 12.0
        
        if s, ok := spec.Config["shape"].(string); ok {
            shape = s
        }
        if o, ok := spec.Config["ocpus"].(float64); ok {
            ocpus = o
        }
        if m, ok := spec.Config["memory_gb"].(float64); ok {
            memoryGB = m
        }
        
        // Get availability domain
        ads, err := core.GetAvailabilityDomains(ctx, &core.GetAvailabilityDomainsArgs{
            CompartmentId: p.compartment,
        })
        if err != nil {
            return fmt.Errorf("failed to get availability domains: %w", err)
        }
        
        if len(ads.AvailabilityDomains) == 0 {
            return fmt.Errorf("no availability domains found")
        }
        
        // Get Ubuntu ARM image
        images, err := core.GetImages(ctx, &core.GetImagesArgs{
            CompartmentId:          p.compartment,
            OperatingSystem:        pulumi.StringRef("Canonical Ubuntu"),
            OperatingSystemVersion: pulumi.StringRef("22.04"),
            Shape:                  pulumi.StringRef(shape),
        })
        if err != nil {
            return fmt.Errorf("failed to get images: %w", err)
        }
        
        if len(images.Images) == 0 {
            return fmt.Errorf("no suitable Ubuntu 22.04 images found for shape %s", shape)
        }
        
        // Read SSH public key
        sshKeyPath := os.ExpandEnv("$HOME/.ssh/id_rsa.pub")
        sshKey, err := os.ReadFile(sshKeyPath)
        if err != nil {
            return fmt.Errorf("failed to read SSH key from %s: %w", sshKeyPath, err)
        }
        
        // Create cloud-init (basic for now, will add WireGuard/K3s in Phase 2)
        cloudInit := generateBasicCloudInit()
        
        // Create instance in existing subnet
        instance, err := core.NewInstance(ctx, spec.Name, &core.InstanceArgs{
            AvailabilityDomain: pulumi.String(ads.AvailabilityDomains[0].Name),
            CompartmentId:      pulumi.String(p.compartment),
            Shape:              pulumi.String(shape),
            ShapeConfig: &core.InstanceShapeConfigArgs{
                Ocpus:       pulumi.Float64(ocpus),
                MemoryInGbs: pulumi.Float64(memoryGB),
            },
            SourceDetails: &core.InstanceSourceDetailsArgs{
                SourceType: pulumi.String("image"),
                SourceId:   pulumi.String(images.Images[0].Id),
            },
            DisplayName: pulumi.String(spec.Name),
            CreateVnicDetails: &core.InstanceCreateVnicDetailsArgs{
                SubnetId:       pulumi.String(network.SubnetID()),
                AssignPublicIp: pulumi.Bool(true),
            },
            Metadata: pulumi.StringMap{
                "ssh_authorized_keys": pulumi.String(string(sshKey)),
                "user_data":           pulumi.String(base64.StdEncoding.EncodeToString([]byte(cloudInit))),
            },
        })
        if err != nil {
            return fmt.Errorf("failed to create instance: %w", err)
        }
        
        // Export instance details
        ctx.Export("oracle_instances", pulumi.Map{
            spec.Name: pulumi.Map{
                "id":         instance.ID(),
                "public_ip":  instance.PublicIp,
                "private_ip": instance.PrivateIp,
                "state":      instance.State,
                "shape":      instance.Shape,
                "network":    pulumi.String(network.Name()),
            },
        })
        
        return nil
    }
}

func (p *OracleProvider) GetCompute(ctx context.Context, name string) (provider.Resource, error) {
    outputs, err := p.backend.GetOutputs(ctx)
    if err != nil {
        return nil, err
    }
    
    instancesOutput, ok := outputs["oracle_instances"]
    if !ok {
        return nil, fmt.Errorf("instance %s not found", name)
    }
    
    instancesMap, ok := instancesOutput.Value.(map[string]interface{})
    if !ok {
        return nil, fmt.Errorf("unexpected instances format")
    }
    
    instanceData, ok := instancesMap[name]
    if !ok {
        return nil, fmt.Errorf("instance %s not found", name)
    }
    
    dataMap := instanceData.(map[string]interface{})
    
    return &OracleInstance{
        id:          getString(dataMap, "id"),
        name:        name,
        publicIP:    getString(dataMap, "public_ip"),
        privateIP:   getString(dataMap, "private_ip"),
        state:       getString(dataMap, "state"),
        shape:       getString(dataMap, "shape"),
        networkName: getString(dataMap, "network"),
        provider:    "oracle",
    }, nil
}

func (p *OracleProvider) ListCompute(ctx context.Context) ([]provider.Resource, error) {
    outputs, err := p.backend.GetOutputs(ctx)
    if err != nil {
        return nil, err
    }
    
    instancesOutput, ok := outputs["oracle_instances"]
    if !ok {
        return []provider.Resource{}, nil
    }
    
    instancesMap, ok := instancesOutput.Value.(map[string]interface{})
    if !ok {
        return nil, fmt.Errorf("unexpected instances format")
    }
    
    var instances []provider.Resource
    for name, data := range instancesMap {
        dataMap := data.(map[string]interface{})
        instances = append(instances, &OracleInstance{
            id:          getString(dataMap, "id"),
            name:        name,
            publicIP:    getString(dataMap, "public_ip"),
            privateIP:   getString(dataMap, "private_ip"),
            state:       getString(dataMap, "state"),
            shape:       getString(dataMap, "shape"),
            networkName: getString(dataMap, "network"),
            provider:    "oracle",
        })
    }
    
    return instances, nil
}

func (p *OracleProvider) DeleteCompute(ctx context.Context, name string) error {
    // For MVP: Destroy destroys everything
    // Later phases will implement selective deletion
    return p.backend.Destroy(ctx)
}

// Helper functions

func getString(data map[string]interface{}, key string) string {
    if val, ok := data[key]; ok {
        if str, ok := val.(string); ok {
            return str
        }
    }
    return ""
}

func generateBasicCloudInit() string {
    return `#cloud-config
packages:
  - curl
  - wget
  - vim

package_update: true
package_upgrade: true

runcmd:
  - echo "Instance initialized" > /tmp/init-complete
`
}
```

**Questions for Claude Code:**
- "Why does CreateCompute need to call GetNetwork first?"
- "How does Pulumi know to update both networks and instances in one Up call?"
- "What happens if we create an instance before its network exists?"
- "Why base64 encode cloud-init data?"

### Step 1.7: Configuration Management

**Learning Focus:** Viper configuration, Oracle Cloud credentials

**Tasks:**

1. Create `pkg/config/config.go`:

```go
package config

import (
    "fmt"
    "os"
    "path/filepath"
    
    "github.com/spf13/viper"
)

type Config struct {
    Pulumi    PulumiConfig              `yaml:"pulumi"`
    Providers map[string]ProviderConfig `yaml:"providers"`
}

type PulumiConfig struct {
    ProjectName string `yaml:"project_name"`
    Stack       string `yaml:"stack"`
}

type ProviderConfig struct {
    Enabled  bool                   `yaml:"enabled"`
    Settings map[string]interface{} `yaml:"settings"`
}

func Load() (*Config, error) {
    home, err := os.UserHomeDir()
    if err != nil {
        return nil, err
    }
    
    configPath := filepath.Join(home, ".multicloud")
    configFile := filepath.Join(configPath, "config.yaml")
    
    // Create config directory if it doesn't exist
    if err := os.MkdirAll(configPath, 0755); err != nil {
        return nil, err
    }
    
    viper.SetConfigFile(configFile)
    viper.SetConfigType("yaml")
    
    // Read config
    if err := viper.ReadInConfig(); err != nil {
        if _, ok := err.(viper.ConfigFileNotFoundError); ok {
            return createDefaultConfig(configFile)
        }
        return nil, err
    }
    
    var cfg Config
    if err := viper.Unmarshal(&cfg); err != nil {
        return nil, err
    }
    
    return &cfg, nil
}

func createDefaultConfig(path string) (*Config, error) {
    cfg := &Config{
        Pulumi: PulumiConfig{
            ProjectName: "multicloud",
            Stack:       "dev",
        },
        Providers: map[string]ProviderConfig{
            "oracle": {
                Enabled: false,
                Settings: map[string]interface{}{
                    "region":      "uk-london-1",
                    "compartment": "YOUR_COMPARTMENT_OCID_HERE",
                },
            },
        },
    }
    
    viper.Set("pulumi", cfg.Pulumi)
    viper.Set("providers", cfg.Providers)
    
    if err := viper.WriteConfigAs(path); err != nil {
        return nil, err
    }
    
    fmt.Printf("Created default config at %s\n", path)
    fmt.Println("Please edit this file and set your Oracle compartment OCID")
    fmt.Println("Then set enabled: true for the oracle provider")
    
    return cfg, nil
}
```

**Questions for Claude Code:**
- "Where does Oracle Cloud authentication come from if not in config?"
- "How does Viper handle environment variable overrides?"
- "Should sensitive values like compartment ID be in this file?"

### Step 1.8: Provider Registry

**Learning Focus:** Registry pattern, provider initialization

**Tasks:**

1. Create `pkg/provider/registry.go`:

```go
package provider

import (
    "fmt"
    "sync"
)

type Registry struct {
    providers map[string]Provider
    mu        sync.RWMutex
}

func NewRegistry() *Registry {
    return &Registry{
        providers: make(map[string]Provider),
    }
}

func (r *Registry) Register(provider Provider) {
    r.mu.Lock()
    defer r.mu.Unlock()
    r.providers[provider.Name()] = provider
}

func (r *Registry) Get(name string) (Provider, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()
    
    p, ok := r.providers[name]
    if !ok {
        return nil, fmt.Errorf("provider %s not found", name)
    }
    return p, nil
}

func (r *Registry) All() []Provider {
    r.mu.RLock()
    defer r.mu.RUnlock()
    
    providers := make([]Provider, 0, len(r.providers))
    for _, p := range r.providers {
        providers = append(providers, p)
    }
    return providers
}
```

### Step 1.9: Manager Implementation

**Learning Focus:** Layered orchestration (networks first, then compute)

**Tasks:**

1. Create `pkg/manager/manager.go`:

```go
package manager

import (
    "context"
    "fmt"
    
    "github.com/yourusername/multicloud/pkg/config"
    "github.com/yourusername/multicloud/pkg/provider"
    "github.com/yourusername/multicloud/pkg/provider/oracle"
    pulumibackend "github.com/yourusername/multicloud/pkg/provider/pulumi"
    "github.com/yourusername/multicloud/pkg/spec"
)

type Manager struct {
    registry *provider.Registry
    config   *config.Config
}

func New(cfg *config.Config) (*Manager, error) {
    registry := provider.NewRegistry()
    
    // Initialize Pulumi backend (shared across providers)
    ctx := context.Background()
    backend, err := pulumibackend.NewBackend(
        ctx,
        cfg.Pulumi.ProjectName,
        cfg.Pulumi.Stack,
    )
    if err != nil {
        return nil, fmt.Errorf("failed to initialize pulumi backend: %w", err)
    }
    
    // Register Oracle provider if enabled
    if oracleCfg, ok := cfg.Providers["oracle"]; ok && oracleCfg.Enabled {
        compartment := oracleCfg.Settings["compartment"].(string)
        region := oracleCfg.Settings["region"].(string)
        
        registry.Register(oracle.NewOracleProvider(backend, compartment, region))
    }
    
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
        provider, err := m.registry.Get(netDef.Provider)
        if err != nil {
            return fmt.Errorf("provider %s not found: %w", netDef.Provider, err)
        }
        
        netSpec := provider.NetworkSpec{
            Name:     netDef.Name,
            Provider: netDef.Provider,
            Config:   netDef.Config,
        }
        
        _, err = provider.CreateNetwork(ctx, netSpec)
        if err != nil {
            return fmt.Errorf("failed to create network %s: %w", netDef.Name, err)
        }
    }
    
    // Phase 2: Create all compute resources
    fmt.Println("\n=== Creating Compute Resources ===")
    for _, compDef := range infra.Spec.Compute {
        provider, err := m.registry.Get(compDef.Provider)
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
        
        _, err = provider.CreateCompute(ctx, compSpec)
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
    
    for _, p := range m.registry.All() {
        // For MVP, each provider's Destroy removes everything
        if err := p.DeleteNetwork(ctx, ""); err != nil {
            return err
        }
    }
    
    fmt.Println("✓ Infrastructure destroyed")
    return nil
}
```

**Questions for Claude Code:**
- "Why create networks before compute?"
- "What happens if network creation fails halfway through?"
- "How would we handle rollback in Apply?"

### Step 1.10: CLI Implementation

**Learning Focus:** Cobra CLI, command structure

**Tasks:**

1. Create `cmd/root.go`:

```go
package cmd

import (
    "fmt"
    "os"
    
    "github.com/spf13/cobra"
    "github.com/yourusername/multicloud/pkg/config"
    "github.com/yourusername/multicloud/pkg/manager"
)

var (
    cfgFile string
    mgr     *manager.Manager
)

var rootCmd = &cobra.Command{
    Use:   "multicloud",
    Short: "Multi-cloud infrastructure management",
    Long:  `A unified CLI for managing infrastructure across multiple cloud providers`,
    PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
        cfg, err := config.Load()
        if err != nil {
            return fmt.Errorf("failed to load config: %w", err)
        }
        
        mgr, err = manager.New(cfg)
        if err != nil {
            return fmt.Errorf("failed to initialize manager: %w", err)
        }
        
        return nil
    },
}

func Execute() {
    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}

func init() {
    rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.multicloud/config.yaml)")
}
```

2. Create `cmd/apply.go`:

```go
package cmd

import (
    "github.com/spf13/cobra"
    "github.com/yourusername/multicloud/pkg/spec"
)

var applyCmd = &cobra.Command{
    Use:   "apply [infrastructure.yaml]",
    Short: "Create or update infrastructure",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        infra, err := spec.Parse(args[0])
        if err != nil {
            return err
        }
        
        return mgr.Apply(cmd.Context(), infra)
    },
}

func init() {
    rootCmd.AddCommand(applyCmd)
}
```

3. Create `cmd/resources.go`:

```go
package cmd

import (
    "fmt"
    
    "github.com/spf13/cobra"
)

var resourcesCmd = &cobra.Command{
    Use:   "resources",
    Short: "Manage resources",
}

var resourcesListCmd = &cobra.Command{
    Use:   "list",
    Short: "List all resources",
    RunE: func(cmd *cobra.Command, args []string) error {
        // List networks
        networks, err := mgr.ListNetworks(cmd.Context())
        if err != nil {
            return err
        }
        
        if len(networks) > 0 {
            fmt.Println("\n=== Networks ===")
            fmt.Printf("%-20s %-15s %-15s\n", "NAME", "PROVIDER", "CIDR")
            fmt.Println("---------------------------------------------------")
            for _, net := range networks {
                fmt.Printf("%-20s %-15s %-15s\n",
                    net.Name(),
                    net.Provider(),
                    net.CIDR(),
                )
            }
        }
        
        // List compute
        compute, err := mgr.ListCompute(cmd.Context())
        if err != nil {
            return err
        }
        
        if len(compute) > 0 {
            fmt.Println("\n=== Compute ===")
            fmt.Printf("%-20s %-15s %-15s %-15s\n", "NAME", "PROVIDER", "NETWORK", "PUBLIC IP")
            fmt.Println("----------------------------------------------------------------------")
            for _, res := range compute {
                publicIP := res.Metadata()["public_ip"]
                fmt.Printf("%-20s %-15s %-15s %-15s\n",
                    res.Name(),
                    res.Provider(),
                    res.NetworkName(),
                    publicIP,
                )
            }
        }
        
        return nil
    },
}

func init() {
    rootCmd.AddCommand(resourcesCmd)
    resourcesCmd.AddCommand(resourcesListCmd)
}
```

4. Create `cmd/destroy.go`:

```go
package cmd

import (
    "github.com/spf13/cobra"
)

var destroyCmd = &cobra.Command{
    Use:   "destroy",
    Short: "Destroy all infrastructure",
    RunE: func(cmd *cobra.Command, args []string) error {
        return mgr.Destroy(cmd.Context())
    },
}

func init() {
    rootCmd.AddCommand(destroyCmd)
}
```

5. Create `main.go`:

```go
package main

import "github.com/yourusername/multicloud/cmd"

func main() {
    cmd.Execute()
}
```

### Step 1.11: Testing Phase 1

**Learning Focus:** End-to-end testing, Oracle Cloud setup

**Setup Oracle Cloud:**

1. Log in to Oracle Cloud Console
2. Get your compartment OCID:
   - Navigate to Identity → Compartments
   - Copy the OCID of your root compartment or create a new one

3. Set up Oracle CLI config (for authentication):
```bash
mkdir -p ~/.oci
```

Create `~/.oci/config`:
```ini
[DEFAULT]
user=YOUR_USER_OCID
fingerprint=YOUR_KEY_FINGERPRINT
tenancy=YOUR_TENANCY_OCID
region=uk-london-1
key_file=~/.oci/oci_api_key.pem
```

4. Update multicloud config:
```bash
vim ~/.multicloud/config.yaml
```

Set your compartment OCID and enable Oracle:
```yaml
pulumi:
  project_name: multicloud
  stack: dev

providers:
  oracle:
    enabled: true
    settings:
      region: uk-london-1
      compartment: ocid1.compartment.oc1..your-compartment-id
```

**Build and test:**

```bash
# Build the tool
go build -o multicloud

# Test configuration
./multicloud resources list
# Should show empty (no resources yet)

# Apply infrastructure
./multicloud apply infrastructure.yaml
```

**Expected output:**
```
Applying infrastructure: my-k3s-cluster

=== Creating Networks ===
Creating network oracle-net...
... (Pulumi output) ...
✓ Network oracle-net created

=== Creating Compute Resources ===
Creating compute oracle-cp...
... (Pulumi output) ...
✓ Compute oracle-cp created

Creating compute oracle-worker-1...
... (Pulumi output) ...
✓ Compute oracle-worker-1 created

✓ Infrastructure applied successfully
```

**List resources:**
```bash
./multicloud resources list
```

**Expected output:**
```
=== Networks ===
NAME                 PROVIDER        CIDR           
---------------------------------------------------
oracle-net           oracle          10.0.0.0/16    

=== Compute ===
NAME                 PROVIDER        NETWORK         PUBLIC IP      
----------------------------------------------------------------------
oracle-cp            oracle          oracle-net      xxx.xxx.xxx.xxx
oracle-worker-1      oracle          oracle-net      yyy.yyy.yyy.yyy
```

**Verify in Oracle Cloud Console:**
- Check VCN was created
- Check 2 instances are running
- Check they're in the same VCN

**Destroy when done:**
```bash
./multicloud destroy
```

### Checkpoint Questions for Phase 1:

✅ Can you create a network?
✅ Can you create VMs on that network?
✅ Do multiple VMs share the same network?
✅ Can you list networks and compute separately?
✅ Can you destroy everything cleanly?
✅ Do you understand the layered model (networks → compute)?

---

## Phase 1.5: Docker Provider for Local VMs

**Goal:** Create a Docker-based provider that runs actual containers as "VMs" for local testing and development.

**Why Docker Provider:**
- Test with real resources (not just mock data)
- Actually SSH into containers
- Test network layer with real Docker networks
- Fast iteration without cloud API delays or costs
- Practice multi-provider scenarios locally
- Foundation for integration tests

**What You'll Achieve:**
- Create Docker networks
- Run Ubuntu containers as "VM" instances
- SSH into containers
- Test multi-instance setups locally
- Verify WireGuard installation (Phase 2)
- Practice before deploying to real clouds

**Key Concept:** Containers can simulate VMs well enough for development and testing.

### Step 1.5.1: Docker Network Type

**Learning Focus:** Docker SDK, network management

**Tasks:**

1. Install Docker SDK:
```bash
go get github.com/docker/docker@latest
```

2. Create `pkg/provider/docker/network.go`:

```go
package docker

import "github.com/yourusername/multicloud/pkg/provider"

type DockerNetwork struct {
    id       string
    name     string
    cidr     string
    provider string
}

func (n *DockerNetwork) ID() string {
    return n.id
}

func (n *DockerNetwork) Name() string {
    return n.name
}

func (n *DockerNetwork) Provider() string {
    return n.provider
}

func (n *DockerNetwork) CIDR() string {
    return n.cidr
}

func (n *DockerNetwork) SubnetID() string {
    // Docker networks don't have separate subnets
    return n.id
}

func (n *DockerNetwork) Metadata() map[string]interface{} {
    return map[string]interface{}{
        "cidr":       n.cidr,
        "network_id": n.id,
    }
}
```

### Step 1.5.2: Docker Instance Type

**Tasks:**

1. Create `pkg/provider/docker/instance.go`:

```go
package docker

import "github.com/yourusername/multicloud/pkg/provider"

type DockerInstance struct {
    id          string
    name        string
    containerID string
    ip          string
    state       string
    networkName string
    provider    string
}

func (i *DockerInstance) ID() string {
    return i.id
}

func (i *DockerInstance) Name() string {
    return i.name
}

func (i *DockerInstance) Type() provider.ResourceType {
    return provider.ResourceTypeContainer
}

func (i *DockerInstance) Status() provider.ResourceStatus {
    switch i.state {
    case "running":
        return provider.ResourceStatusRunning
    case "exited":
        return provider.ResourceStatusStopped
    default:
        return provider.ResourceStatusUnknown
    }
}

func (i *DockerInstance) Provider() string {
    return i.provider
}

func (i *DockerInstance) NetworkName() string {
    return i.networkName
}

func (i *DockerInstance) Metadata() map[string]interface{} {
    return map[string]interface{}{
        "container_id": i.containerID,
        "ip":           i.ip,
        "state":        i.state,
        "network":      i.networkName,
    }
}

// For SSH access (use docker exec for now, real SSH in Phase 2)
func (i *DockerInstance) PublicIP() string {
    return i.ip
}

func (i *DockerInstance) ContainerID() string {
    return i.containerID
}
```

### Step 1.5.3: Docker Provider Implementation

**Learning Focus:** Docker API, container lifecycle

**Tasks:**

1. Create `pkg/provider/docker/docker.go`:

```go
package docker

import (
    "context"
    "fmt"
    
    "github.com/docker/docker/api/types"
    "github.com/docker/docker/api/types/container"
    "github.com/docker/docker/api/types/network"
    "github.com/docker/docker/client"
    "github.com/yourusername/multicloud/pkg/provider"
)

type DockerProvider struct {
    client *client.Client
}

func NewDockerProvider() (*DockerProvider, error) {
    cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
    if err != nil {
        return nil, fmt.Errorf("failed to create Docker client: %w", err)
    }
    
    return &DockerProvider{client: cli}, nil
}

func (p *DockerProvider) Name() string {
    return "docker"
}

func (p *DockerProvider) Ping(ctx context.Context) error {
    _, err := p.client.Ping(ctx)
    return err
}

func (p *DockerProvider) CreateNetwork(ctx context.Context, spec provider.NetworkSpec) (provider.Network, error) {
    cidr := "172.20.0.0/16"
    if c, ok := spec.Config["cidr"].(string); ok {
        cidr = c
    }
    
    // Create Docker network
    networkResp, err := p.client.NetworkCreate(ctx, spec.Name, types.NetworkCreate{
        Driver: "bridge",
        IPAM: &network.IPAM{
            Config: []network.IPAMConfig{
                {
                    Subnet: cidr,
                },
            },
        },
        Labels: map[string]string{
            "multicloud": "true",
            "name":       spec.Name,
        },
    })
    if err != nil {
        return nil, fmt.Errorf("failed to create Docker network: %w", err)
    }
    
    fmt.Printf("✓ Docker network %s created (CIDR: %s)\n", spec.Name, cidr)
    
    return &DockerNetwork{
        id:       networkResp.ID,
        name:     spec.Name,
        cidr:     cidr,
        provider: "docker",
    }, nil
}

func (p *DockerProvider) GetNetwork(ctx context.Context, name string) (provider.Network, error) {
    networks, err := p.client.NetworkList(ctx, types.NetworkListOptions{})
    if err != nil {
        return nil, err
    }
    
    for _, net := range networks {
        if net.Name == name {
            cidr := ""
            if len(net.IPAM.Config) > 0 {
                cidr = net.IPAM.Config[0].Subnet
            }
            
            return &DockerNetwork{
                id:       net.ID,
                name:     net.Name,
                cidr:     cidr,
                provider: "docker",
            }, nil
        }
    }
    
    return nil, fmt.Errorf("network %s not found", name)
}

func (p *DockerProvider) ListNetworks(ctx context.Context) ([]provider.Network, error) {
    networks, err := p.client.NetworkList(ctx, types.NetworkListOptions{
        Filters: filters.NewArgs(filters.Arg("label", "multicloud=true")),
    })
    if err != nil {
        return nil, err
    }
    
    var result []provider.Network
    for _, net := range networks {
        cidr := ""
        if len(net.IPAM.Config) > 0 {
            cidr = net.IPAM.Config[0].Subnet
        }
        
        result = append(result, &DockerNetwork{
            id:       net.ID,
            name:     net.Name,
            cidr:     cidr,
            provider: "docker",
        })
    }
    
    return result, nil
}

func (p *DockerProvider) DeleteNetwork(ctx context.Context, name string) error {
    err := p.client.NetworkRemove(ctx, name)
    if err != nil {
        return err
    }
    
    fmt.Printf("✓ Docker network %s deleted\n", name)
    return nil
}

func (p *DockerProvider) CreateCompute(ctx context.Context, spec provider.ComputeSpec) (provider.Resource, error) {
    // Pull Ubuntu image if not present
    _, _, err := p.client.ImageInspectWithRaw(ctx, "ubuntu:22.04")
    if err != nil {
        fmt.Println("Pulling ubuntu:22.04 image...")
        _, err = p.client.ImagePull(ctx, "ubuntu:22.04", types.ImagePullOptions{})
        if err != nil {
            return nil, fmt.Errorf("failed to pull image: %w", err)
        }
    }
    
    // Create container
    resp, err := p.client.ContainerCreate(ctx,
        &container.Config{
            Image: "ubuntu:22.04",
            Cmd:   []string{"sleep", "infinity"}, // Keep container alive
            Labels: map[string]string{
                "multicloud": "true",
                "name":       spec.Name,
                "network":    spec.NetworkName,
            },
        },
        &container.HostConfig{
            NetworkMode: container.NetworkMode(spec.NetworkName),
        },
        nil, nil, spec.Name)
    
    if err != nil {
        return nil, fmt.Errorf("failed to create container: %w", err)
    }
    
    // Start container
    if err := p.client.ContainerStart(ctx, resp.ID, types.ContainerStartOptions{}); err != nil {
        return nil, fmt.Errorf("failed to start container: %w", err)
    }
    
    // Get container details for IP
    inspect, err := p.client.ContainerInspect(ctx, resp.ID)
    if err != nil {
        return nil, fmt.Errorf("failed to inspect container: %w", err)
    }
    
    ip := ""
    if netSettings, ok := inspect.NetworkSettings.Networks[spec.NetworkName]; ok {
        ip = netSettings.IPAddress
    }
    
    fmt.Printf("✓ Docker container %s created (IP: %s)\n", spec.Name, ip)
    
    return &DockerInstance{
        id:          spec.Name,
        name:        spec.Name,
        containerID: resp.ID,
        ip:          ip,
        state:       "running",
        networkName: spec.NetworkName,
        provider:    "docker",
    }, nil
}

func (p *DockerProvider) GetCompute(ctx context.Context, name string) (provider.Resource, error) {
    containers, err := p.client.ContainerList(ctx, types.ContainerListOptions{
        All: true,
        Filters: filters.NewArgs(
            filters.Arg("label", "multicloud=true"),
            filters.Arg("label", "name="+name),
        ),
    })
    if err != nil {
        return nil, err
    }
    
    if len(containers) == 0 {
        return nil, fmt.Errorf("container %s not found", name)
    }
    
    c := containers[0]
    
    ip := ""
    networkName := ""
    if len(c.NetworkSettings.Networks) > 0 {
        for netName, netSettings := range c.NetworkSettings.Networks {
            networkName = netName
            ip = netSettings.IPAddress
            break
        }
    }
    
    return &DockerInstance{
        id:          name,
        name:        name,
        containerID: c.ID,
        ip:          ip,
        state:       c.State,
        networkName: networkName,
        provider:    "docker",
    }, nil
}

func (p *DockerProvider) ListCompute(ctx context.Context) ([]provider.Resource, error) {
    containers, err := p.client.ContainerList(ctx, types.ContainerListOptions{
        All: true,
        Filters: filters.NewArgs(filters.Arg("label", "multicloud=true")),
    })
    if err != nil {
        return nil, err
    }
    
    var result []provider.Resource
    for _, c := range containers {
        name := c.Labels["name"]
        networkName := c.Labels["network"]
        
        ip := ""
        if len(c.NetworkSettings.Networks) > 0 {
            for _, netSettings := range c.NetworkSettings.Networks {
                ip = netSettings.IPAddress
                break
            }
        }
        
        result = append(result, &DockerInstance{
            id:          name,
            name:        name,
            containerID: c.ID,
            ip:          ip,
            state:       c.State,
            networkName: networkName,
            provider:    "docker",
        })
    }
    
    return result, nil
}

func (p *DockerProvider) DeleteCompute(ctx context.Context, name string) error {
    // Stop and remove container
    err := p.client.ContainerStop(ctx, name, container.StopOptions{})
    if err != nil {
        return err
    }
    
    err = p.client.ContainerRemove(ctx, name, types.ContainerRemoveOptions{})
    if err != nil {
        return err
    }
    
    fmt.Printf("✓ Docker container %s deleted\n", name)
    return nil
}
```

**Questions for Claude Code:**
- "How does Docker networking differ from cloud VPCs?"
- "Why use 'sleep infinity' to keep containers running?"
- "What's the difference between container.Stop and container.Remove?"

### Step 1.5.4: Register Docker Provider

**Tasks:**

1. Update `pkg/manager/manager.go`:

```go
import (
    "github.com/yourusername/multicloud/pkg/provider/docker"
)

func New(cfg *config.Config) (*Manager, error) {
    registry := provider.NewRegistry()
    
    // Always register mock provider
    registry.Register(mock.NewMockProvider("mock"))
    
    // Register Docker provider if Docker is available
    if dockerCfg, ok := cfg.Providers["docker"]; ok && dockerCfg.Enabled {
        dockerProvider, err := docker.NewDockerProvider()
        if err != nil {
            fmt.Printf("Warning: Docker provider unavailable: %v\n", err)
        } else {
            registry.Register(dockerProvider)
        }
    }
    
    // ... rest of provider registration
}
```

2. Update `~/.multicloud/config.yaml`:

```yaml
providers:
  docker:
    enabled: true
    # No settings needed, uses Docker daemon from environment
```

### Step 1.5.5: Test Docker Provider

**Tasks:**

1. Create `infrastructure-docker.yaml`:

```yaml
apiVersion: multicloud/v1
kind: Infrastructure
metadata:
  name: docker-test
  
spec:
  networks:
    - name: docker-net
      provider: docker
      config:
        cidr: 172.20.0.0/16
        
  compute:
    - name: docker-vm-1
      provider: docker
      type: container
      network: docker-net
      
    - name: docker-vm-2
      provider: docker
      type: container
      network: docker-net
```

2. Test:

```bash
# Apply infrastructure
./multicloud apply infrastructure-docker.yaml

# List resources
./multicloud resources list

# Verify with Docker CLI
docker ps
docker network ls

# Execute commands in container (using docker exec for now)
docker exec docker-vm-1 hostname
docker exec docker-vm-1 ip addr

# Destroy
./multicloud destroy
```

**Expected output:**
```
=== Creating Networks ===
✓ Docker network docker-net created (CIDR: 172.20.0.0/16)

=== Creating Compute Resources ===
Pulling ubuntu:22.04 image...
✓ Docker container docker-vm-1 created (IP: 172.20.0.2)
✓ Docker container docker-vm-2 created (IP: 172.20.0.3)

✓ Infrastructure applied successfully
```

### Checkpoint Questions for Phase 1.5:

✅ Can you create Docker networks?
✅ Can you run containers on those networks?
✅ Can containers communicate on the Docker network?
✅ Can you list and destroy Docker resources?
✅ Do you see how Docker simulates cloud infrastructure?

**Why This Matters:**
- Fast local testing without cloud costs
- Real resources you can interact with
- Practice multi-instance scenarios
- Foundation for testing WireGuard and K3s locally
- Can develop offline

---

## Phase 2: WireGuard and SSH Access

**Goal:** Add WireGuard mesh networking via cloud-init and SSH capabilities for remote access.

**Why This Phase:**
- SSH access lets you verify VMs are working
- WireGuard creates private network across clouds
- Foundation for K3s cluster communication

### Step 2.1: SSH Utilities

**Learning Focus:** Go SSH library, remote execution

**Tasks:**

1. Create `pkg/ssh/ssh.go`:

```go
package ssh

import (
    "fmt"
    "os"
    
    "golang.org/x/crypto/ssh"
)

func Connect(address string) (*ssh.Client, error) {
    // Read private key
    key, err := os.ReadFile(os.ExpandEnv("$HOME/.ssh/id_rsa"))
    if err != nil {
        return nil, fmt.Errorf("failed to read SSH key: %w", err)
    }
    
    signer, err := ssh.ParsePrivateKey(key)
    if err != nil {
        return nil, fmt.Errorf("failed to parse private key: %w", err)
    }
    
    config := &ssh.ClientConfig{
        User: "ubuntu",
        Auth: []ssh.AuthMethod{
            ssh.PublicKeys(signer),
        },
        HostKeyCallback: ssh.InsecureIgnoreHostKey(),
    }
    
    client, err := ssh.Dial("tcp", address+":22", config)
    if err != nil {
        return nil, fmt.Errorf("failed to connect: %w", err)
    }
    
    return client, nil
}

func Execute(client *ssh.Client, command string) (string, error) {
    session, err := client.NewSession()
    if err != nil {
        return "", err
    }
    defer session.Close()
    
    output, err := session.CombinedOutput(command)
    return string(output), err
}
```

2. Add SSH interface to Resource:

```go
// In pkg/provider/provider.go, add:

type SSHCapable interface {
    Resource
    PublicIP() string
}
```

3. Implement for OracleInstance:

```go
// In pkg/provider/oracle/instance.go, add:

func (i *OracleInstance) PublicIP() string {
    return i.publicIP
}
```

4. Add exec command:

```go
// cmd/exec.go
package cmd

import (
    "fmt"
    "strings"
    
    "github.com/spf13/cobra"
    "github.com/yourusername/multicloud/pkg/provider"
    "github.com/yourusername/multicloud/pkg/ssh"
)

var execCmd = &cobra.Command{
    Use:   "exec [resource-name] [command]",
    Short: "Execute command on resource via SSH",
    Args:  cobra.MinimumNArgs(2),
    RunE: func(cmd *cobra.Command, args []string) error {
        resourceName := args[0]
        command := strings.Join(args[1:], " ")
        
        // Get compute resource
        compute, err := mgr.ListCompute(cmd.Context())
        if err != nil {
            return err
        }
        
        var target provider.Resource
        for _, res := range compute {
            if res.Name() == resourceName {
                target = res
                break
            }
        }
        
        if target == nil {
            return fmt.Errorf("resource %s not found", resourceName)
        }
        
        sshCapable, ok := target.(provider.SSHCapable)
        if !ok {
            return fmt.Errorf("resource does not support SSH")
        }
        
        // Connect and execute
        client, err := ssh.Connect(sshCapable.PublicIP())
        if err != nil {
            return err
        }
        defer client.Close()
        
        output, err := ssh.Execute(client, command)
        if err != nil {
            return err
        }
        
        fmt.Print(output)
        return nil
    },
}

func init() {
    rootCmd.AddCommand(execCmd)
}
```

### Step 2.2: WireGuard Cloud-Init

**Learning Focus:** Cloud-init, WireGuard configuration

**Tasks:**

1. Update `generateBasicCloudInit()` in oracle.go:

```go
func generateCloudInit(config map[string]interface{}) string {
    // Check if WireGuard config exists
    wgConfig, hasWG := config["wireguard"].(map[string]interface{})
    
    if !hasWG {
        return generateBasicCloudInit()
    }
    
    wgIP := wgConfig["ip"].(string)
    role := wgConfig["role"].(string)
    
    cloudInit := `#cloud-config
packages:
  - wireguard
  - wireguard-tools
  - curl
  - wget

package_update: true
package_upgrade: true

write_files:
  - path: /etc/wireguard/wg0.conf
    permissions: '0600'
    content: |
      [Interface]
      Address = ` + wgIP + `/24
      ListenPort = 51820
      
      # Peers will be added manually for MVP
      
runcmd:
  - systemctl enable wg-quick@wg0
  - systemctl start wg-quick@wg0
  - ufw allow 22/tcp
  - ufw allow 51820/udp
  - ufw --force enable
  - echo "WireGuard initialized" > /tmp/wg-ready
`
    
    return cloudInit
}
```

2. Update infrastructure.yaml to include WireGuard config:

```yaml
spec:
  networks:
    - name: oracle-net
      provider: oracle
      config:
        cidr: 10.0.0.0/16
        
  compute:
    - name: oracle-cp
      provider: oracle
      type: vm
      network: oracle-net
      config:
        shape: VM.Standard.A1.Flex
        ocpus: 2
        memory_gb: 12
        wireguard:
          ip: 10.0.0.1
          role: server
          
    - name: oracle-worker-1
      provider: oracle
      type: vm
      network: oracle-net
      config:
        shape: VM.Standard.A1.Flex
        ocpus: 2
        memory_gb: 6
        wireguard:
          ip: 10.0.0.2
          role: agent
```

3. Test:

```bash
./multicloud apply infrastructure.yaml
./multicloud exec oracle-cp "wg show"
./multicloud exec oracle-cp "ip addr show wg0"
```

**Expected output:**
```
wg0: <POINTOPOINT,NOARP,UP,LOWER_UP> mtu 1420
    inet 10.0.0.1/24 scope global wg0
```

### Checkpoint Questions for Phase 2:

✅ Can you SSH into instances?
✅ Is WireGuard interface created?
✅ Can you execute commands remotely?

---

## Phase 3: K3s Installation

**Goal:** Install K3s on instances via cloud-init and verify cluster formation.

### Step 3.1: K3s Cloud-Init

Update cloud-init to install K3s based on role:

```go
func generateCloudInit(config map[string]interface{}) string {
    // ... WireGuard setup from Phase 2 ...
    
    k3sConfig, hasK3s := config["k3s"].(map[string]interface{})
    if hasK3s {
        role := k3sConfig["role"].(string)
        
        if role == "server" {
            cloudInit += `
  - curl -sfL https://get.k3s.io | sh -s - server \
      --flannel-iface wg0 \
      --node-external-ip ` + wgIP + ` \
      --tls-san ` + wgIP + ` \
      --write-kubeconfig-mode 644
`
        } else if role == "agent" {
            serverIP := k3sConfig["server_ip"].(string)
            cloudInit += `
  - curl -sfL https://get.k3s.io | K3S_URL=https://` + serverIP + `:6443 \
      K3S_TOKEN=YOUR_TOKEN sh -s - agent \
      --flannel-iface wg0 \
      --node-external-ip ` + wgIP + `
`
        }
    }
    
    return cloudInit
}
```

### Step 3.2: Verify K3s

```bash
./multicloud exec oracle-cp "sudo kubectl get nodes"
```

**Checkpoint Questions for Phase 3:**

✅ Is K3s running on control plane?
✅ Did workers join the cluster?
✅ Can you deploy a test pod?

---

## Phase 3.5: KinD Provider for Kubernetes Testing

**Goal:** Create a KinD (Kubernetes in Docker) provider for testing Kubernetes workflows locally without installing K3s.

**Why KinD Provider:**
- Test Kubernetes operations without cloud VMs
- Faster than full K3s cluster setup
- Standard Kubernetes (not K3s-specific)
- Multiple clusters for multi-cloud simulation
- Perfect for testing cluster-level operations
- No WireGuard complexity needed

**What You'll Achieve:**
- Create Kubernetes clusters as "compute" resources
- Multiple clusters simulating multi-cloud
- Deploy workloads to KinD clusters
- Test kubectl commands
- Validate Kubernetes integration logic

**Key Concept:** KinD clusters can simulate cloud-hosted Kubernetes for development purposes.

### Step 3.5.1: KinD Cluster Type

**Learning Focus:** KinD cluster management, Kubernetes client

**Tasks:**

1. Install KinD CLI:
```bash
# macOS
brew install kind

# Linux
curl -Lo ./kind https://kind.sigs.k8s.io/dl/latest/kind-linux-amd64
chmod +x ./kind
sudo mv ./kind /usr/local/bin/kind
```

2. Install dependencies:
```bash
go get sigs.k8s.io/kind@latest
go get k8s.io/client-go@latest
```

3. Create `pkg/provider/kind/cluster.go`:

```go
package kind

import "github.com/yourusername/multicloud/pkg/provider"

type KinDCluster struct {
    id          string
    name        string
    kubeconfig  string
    state       string
    networkName string
    provider    string
}

func (c *KinDCluster) ID() string {
    return c.id
}

func (c *KinDCluster) Name() string {
    return c.name
}

func (c *KinDCluster) Type() provider.ResourceType {
    return provider.ResourceTypeContainer // KinD runs in containers
}

func (c *KinDCluster) Status() provider.ResourceStatus {
    if c.state == "running" {
        return provider.ResourceStatusRunning
    }
    return provider.ResourceStatusStopped
}

func (c *KinDCluster) Provider() string {
    return c.provider
}

func (c *KinDCluster) NetworkName() string {
    return c.networkName
}

func (c *KinDCluster) Metadata() map[string]interface{} {
    return map[string]interface{}{
        "kubeconfig": c.kubeconfig,
        "state":      c.state,
        "network":    c.networkName,
    }
}

func (c *KinDCluster) Kubeconfig() string {
    return c.kubeconfig
}
```

### Step 3.5.2: KinD Provider Implementation

**Learning Focus:** Running KinD programmatically, cluster configuration

**Tasks:**

1. Create `pkg/provider/kind/kind.go`:

```go
package kind

import (
    "context"
    "fmt"
    "os/exec"
    "strings"
    
    "sigs.k8s.io/kind/pkg/cluster"
    "github.com/yourusername/multicloud/pkg/provider"
)

type KinDProvider struct {
    kindProvider *cluster.Provider
}

func NewKinDProvider() (*KinDProvider, error) {
    provider := cluster.NewProvider()
    
    return &KinDProvider{
        kindProvider: provider,
    }, nil
}

func (p *KinDProvider) Name() string {
    return "kind"
}

func (p *KinDProvider) Ping(ctx context.Context) error {
    // Check if kind CLI is available
    _, err := exec.LookPath("kind")
    return err
}

// KinD doesn't have a separate network creation step
// Networks are implicit with Docker
func (p *KinDProvider) CreateNetwork(ctx context.Context, spec provider.NetworkSpec) (provider.Network, error) {
    // For KinD, we'll create a Docker network that clusters can use
    // This is a no-op for MVP - KinD creates its own networks
    fmt.Printf("✓ KinD network %s (implicit)\n", spec.Name)
    
    return &KinDNetwork{
        name:     spec.Name,
        provider: "kind",
    }, nil
}

func (p *KinDProvider) GetNetwork(ctx context.Context, name string) (provider.Network, error) {
    return &KinDNetwork{
        name:     name,
        provider: "kind",
    }, nil
}

func (p *KinDProvider) ListNetworks(ctx context.Context) ([]provider.Network, error) {
    // KinD networks are implicit
    return []provider.Network{}, nil
}

func (p *KinDProvider) DeleteNetwork(ctx context.Context, name string) error {
    // No-op for KinD
    return nil
}

func (p *KinDProvider) CreateCompute(ctx context.Context, spec provider.ComputeSpec) (provider.Resource, error) {
    clusterName := spec.Name
    
    // Create KinD cluster
    err := p.kindProvider.Create(
        clusterName,
        cluster.CreateWithWaitForReady(true),
    )
    if err != nil {
        return nil, fmt.Errorf("failed to create KinD cluster: %w", err)
    }
    
    // Get kubeconfig
    kubeconfig, err := p.kindProvider.KubeConfig(clusterName, false)
    if err != nil {
        return nil, fmt.Errorf("failed to get kubeconfig: %w", err)
    }
    
    fmt.Printf("✓ KinD cluster %s created\n", clusterName)
    
    return &KinDCluster{
        id:          clusterName,
        name:        clusterName,
        kubeconfig:  kubeconfig,
        state:       "running",
        networkName: spec.NetworkName,
        provider:    "kind",
    }, nil
}

func (p *KinDProvider) GetCompute(ctx context.Context, name string) (provider.Resource, error) {
    clusters, err := p.kindProvider.List()
    if err != nil {
        return nil, err
    }
    
    for _, cluster := range clusters {
        if cluster == name {
            kubeconfig, err := p.kindProvider.KubeConfig(name, false)
            if err != nil {
                return nil, err
            }
            
            return &KinDCluster{
                id:         name,
                name:       name,
                kubeconfig: kubeconfig,
                state:      "running",
                provider:   "kind",
            }, nil
        }
    }
    
    return nil, fmt.Errorf("cluster %s not found", name)
}

func (p *KinDProvider) ListCompute(ctx context.Context) ([]provider.Resource, error) {
    clusters, err := p.kindProvider.List()
    if err != nil {
        return nil, err
    }
    
    var result []provider.Resource
    for _, clusterName := range clusters {
        kubeconfig, _ := p.kindProvider.KubeConfig(clusterName, false)
        
        result = append(result, &KinDCluster{
            id:         clusterName,
            name:       clusterName,
            kubeconfig: kubeconfig,
            state:      "running",
            provider:   "kind",
        })
    }
    
    return result, nil
}

func (p *KinDProvider) DeleteCompute(ctx context.Context, name string) error {
    err := p.kindProvider.Delete(name, "")
    if err != nil {
        return err
    }
    
    fmt.Printf("✓ KinD cluster %s deleted\n", name)
    return nil
}
```

2. Create `pkg/provider/kind/network.go`:

```go
package kind

import "github.com/yourusername/multicloud/pkg/provider"

type KinDNetwork struct {
    name     string
    provider string
}

func (n *KinDNetwork) ID() string {
    return n.name
}

func (n *KinDNetwork) Name() string {
    return n.name
}

func (n *KinDNetwork) Provider() string {
    return n.provider
}

func (n *KinDNetwork) CIDR() string {
    return "10.244.0.0/16" // Default KinD pod CIDR
}

func (n *KinDNetwork) SubnetID() string {
    return n.name
}

func (n *KinDNetwork) Metadata() map[string]interface{} {
    return map[string]interface{}{
        "type": "kind-implicit",
    }
}
```

### Step 3.5.3: Register KinD Provider

**Tasks:**

1. Update `pkg/manager/manager.go`:

```go
import (
    "github.com/yourusername/multicloud/pkg/provider/kind"
)

func New(cfg *config.Config) (*Manager, error) {
    // ... existing providers ...
    
    // Register KinD provider if enabled
    if kindCfg, ok := cfg.Providers["kind"]; ok && kindCfg.Enabled {
        kindProvider, err := kind.NewKinDProvider()
        if err != nil {
            fmt.Printf("Warning: KinD provider unavailable: %v\n", err)
        } else {
            registry.Register(kindProvider)
        }
    }
    
    return &Manager{...}
}
```

2. Update config:

```yaml
providers:
  kind:
    enabled: true
```

### Step 3.5.4: Test KinD Provider

**Tasks:**

1. Create `infrastructure-kind.yaml`:

```yaml
apiVersion: multicloud/v1
kind: Infrastructure
metadata:
  name: kind-test
  
spec:
  networks:
    - name: kind-net
      provider: kind
      
  compute:
    # Each "compute" is actually a Kubernetes cluster
    - name: cluster-1
      provider: kind
      type: cluster
      network: kind-net
      
    - name: cluster-2
      provider: kind
      type: cluster
      network: kind-net
```

2. Test:

```bash
# Create clusters
./multicloud apply infrastructure-kind.yaml

# List clusters
./multicloud resources list

# Verify with kind CLI
kind get clusters

# Use kubectl with clusters
kubectl --context kind-cluster-1 get nodes
kubectl --context kind-cluster-2 get nodes

# Deploy something
kubectl --context kind-cluster-1 run nginx --image=nginx
kubectl --context kind-cluster-1 get pods

# Destroy
./multicloud destroy
```

**Expected output:**
```
=== Creating Networks ===
✓ KinD network kind-net (implicit)

=== Creating Compute Resources ===
Creating cluster "cluster-1" ...
 ✓ Ensuring node image (kindest/node:v1.27.3) 🖼
 ✓ Preparing nodes 📦  
 ✓ Writing configuration 📜 
 ✓ Starting control-plane 🕹️ 
 ✓ Installing CNI 🔌 
 ✓ Installing StorageClass 💾 
✓ KinD cluster cluster-1 created

Creating cluster "cluster-2" ...
✓ KinD cluster cluster-2 created
```

### Step 3.5.5: Add Cluster Command

**Learning Focus:** Working with kubeconfig, multiple clusters

**Tasks:**

1. Create `cmd/cluster.go`:

```go
package cmd

import (
    "fmt"
    "os"
    "os/exec"
    
    "github.com/spf13/cobra"
)

var clusterCmd = &cobra.Command{
    Use:   "cluster",
    Short: "Kubernetes cluster operations",
}

var clusterListCmd = &cobra.Command{
    Use:   "list",
    Short: "List all Kubernetes clusters",
    RunE: func(cmd *cobra.Command, args []string) error {
        compute, err := mgr.ListCompute(cmd.Context())
        if err != nil {
            return err
        }
        
        fmt.Printf("%-20s %-15s %-15s\n", "CLUSTER", "PROVIDER", "STATUS")
        fmt.Println("---------------------------------------------------")
        
        for _, res := range compute {
            // Filter for cluster-type resources
            if res.Type() == provider.ResourceTypeContainer {
                fmt.Printf("%-20s %-15s %-15s\n",
                    res.Name(),
                    res.Provider(),
                    resourceStatusString(res.Status()),
                )
            }
        }
        
        return nil
    },
}

var clusterKubeconfigCmd = &cobra.Command{
    Use:   "kubeconfig [cluster-name]",
    Short: "Get kubeconfig for cluster",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        clusterName := args[0]
        
        // Get cluster
        compute, err := mgr.ListCompute(cmd.Context())
        if err != nil {
            return err
        }
        
        for _, res := range compute {
            if res.Name() == clusterName {
                kubeconfig := res.Metadata()["kubeconfig"]
                fmt.Print(kubeconfig)
                return nil
            }
        }
        
        return fmt.Errorf("cluster %s not found", clusterName)
    },
}

func init() {
    rootCmd.AddCommand(clusterCmd)
    clusterCmd.AddCommand(clusterListCmd)
    clusterCmd.AddCommand(clusterKubeconfigCmd)
}
```

2. Test:

```bash
# List clusters
./multicloud cluster list

# Get kubeconfig
./multicloud cluster kubeconfig cluster-1 > /tmp/cluster-1.kubeconfig

# Use it
kubectl --kubeconfig /tmp/cluster-1.kubeconfig get nodes
```

### Checkpoint Questions for Phase 3.5:

✅ Can you create KinD clusters as resources?
✅ Can you manage multiple clusters?
✅ Can you get kubeconfig for each cluster?
✅ Can you deploy to KinD clusters?
✅ Do you see how this simulates multi-cloud Kubernetes?

**Why This Matters:**
- Test Kubernetes operations locally
- Simulate multi-cloud K8s scenarios
- Faster than spinning up real K3s clusters
- Standard Kubernetes API (not K3s-specific)
- Perfect for testing cluster federation, multi-cluster workloads

**Use Cases:**
- Test deploying same app to multiple "clouds" (KinD clusters)
- Practice kubectl workflows
- Develop cluster management features
- Test service mesh across clusters
- Validate multi-cluster monitoring

---

## Phase 4: Add GCP Provider

**Goal:** Prove multi-cloud works by adding Google Cloud.

(Similar structure to Oracle provider but for GCP...)

---

## Phase 5-9: Future Enhancements

- Phase 5: Fly.io provider (containers)
- Phase 6: Health checks and monitoring
- Phase 7: Cloudflare Workers (edge)
- Phase 8: Profiles system (deferred from MVP)
- Phase 9: Documentation and polish

---

## Working with Claude Code

**Best practices:**

1. **Ask questions before coding:**
   - "Why is network layer fundamental?"
   - "How does Pulumi track state?"
   
2. **Test incrementally:**
   - Complete Phase 1 entirely before Phase 2
   - Verify each checkpoint
   
3. **Request explanations:**
   - "Explain how CreateNetwork and CreateCompute interact"
   - "What happens if Pulumi Up fails?"

4. **Example interaction:**
```
You: "I'm on Phase 1, Step 1.6. Can you explain how the Oracle 
      provider builds separate programs for network and compute?"

Claude Code: [Explains separation, state management, why this matters]

You: "That makes sense. Now I want to implement it. Can you walk 
      through the buildNetworkProgram method line by line?"
```

---

## Completion Checklist

### Phase 0.5 (Mock Provider - Testing Framework)
- [ ] Mock provider implements full Provider interface
- [ ] Can create mock networks and compute
- [ ] Infrastructure spec parser validates correctly
- [ ] Manager orchestrates layers (networks → compute)
- [ ] CLI commands work with mock provider
- [ ] Can test without any cloud credentials

### Phase 1 (Oracle - Real Cloud)
- [ ] Infrastructure spec supports networks and compute layers
- [ ] Oracle provider can create networks (VCN, subnet, security)
- [ ] Oracle provider can create compute (VMs in existing networks)
- [ ] Multiple VMs can share one network
- [ ] Can list networks and compute separately
- [ ] Can destroy cleanly
- [ ] Pulumi Automation API integrated

### Phase 1.5 (Docker - Local VMs)
- [ ] Docker provider creates real Docker networks
- [ ] Docker provider runs containers as "VMs"
- [ ] Containers can communicate on Docker networks
- [ ] Can list and destroy Docker resources
- [ ] Fast local testing workflow established

### Phase 2 (SSH + WireGuard)
- [ ] SSH access working to real VMs
- [ ] WireGuard configured via cloud-init
- [ ] Can execute remote commands
- [ ] Can test in Docker containers

### Phase 3 (K3s)
- [ ] K3s installed on control plane
- [ ] Workers can join cluster
- [ ] Can deploy workloads
- [ ] kubectl works with cluster

### Phase 3.5 (KinD - Local Kubernetes)
- [ ] KinD provider creates Kubernetes clusters
- [ ] Can manage multiple KinD clusters
- [ ] Can get kubeconfig for each cluster
- [ ] Can deploy to KinD clusters
- [ ] Test Kubernetes workflows locally

### Phase 4+ (Multi-cloud expansion)
- [ ] GCP provider added
- [ ] Cross-cloud WireGuard mesh
- [ ] Multi-cloud K3s cluster
- [ ] Fly.io provider (containers)
- [ ] Cloudflare Workers (edge)

---

## Key Learnings

**Network layer is fundamental because:**
- VMs need to communicate (K3s, WireGuard)
- Creating VCN per VM wastes resources
- Free tier has network limits (Oracle: 2 VCNs)
- Proper layering matches cloud architecture

**Pulumi Automation API benefits:**
- No manual pulumi commands
- Your tool controls everything
- State managed automatically
- Easy to add providers

**Next steps after MVP:**
- Add profiles for free tier constraints
- Implement selective deletion
- Add more cloud providers
- Build out operational features

Good luck building your multi-cloud infrastructure tool!
