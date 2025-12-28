# Multi-Cloud Infrastructure Management Tool

A unified CLI for managing infrastructure across multiple cloud providers using a network-first architecture.

## Current Status: Phase 0.5 Complete ✅

Phase 0.5 implements a **mock provider** for testing the framework without requiring cloud credentials or API calls.

## Features

- **Network-First Architecture**: Networks are created first and shared by compute resources
- **Provider Abstraction**: Unified interface across multiple cloud providers
- **Layered Infrastructure**: Separate network and compute resource layers
- **YAML-based Configuration**: Declarative infrastructure definitions
- **Mock Provider**: In-memory provider for testing and validation

## Installation

```bash
# Build the binary
go build -o multicloud

# The binary is now ready to use
./multicloud --help
```

## Quick Start

### 1. Initialize Configuration

The tool will automatically create a configuration file on first run:

```bash
./multicloud resources list
```

This creates `~/.multicloud/config.yaml` with the mock provider enabled by default.

### 2. Create Infrastructure Definition

Create an `infrastructure.yaml` file:

```yaml
apiVersion: multicloud/v1
kind: Infrastructure
metadata:
  name: my-setup
  
spec:
  networks:
    - name: test-net
      provider: mock
      config:
        cidr: 10.0.0.0/16
        
  compute:
    - name: control-plane
      provider: mock
      type: vm
      network: test-net
      
    - name: worker-1
      provider: mock
      type: vm
      network: test-net
```

### 3. Apply Infrastructure

```bash
./multicloud apply infrastructure.yaml
```

Output:
```
Applying infrastructure: my-setup

=== Creating Networks ===
✓ Mock network test-net created (CIDR: 10.0.0.0/16)

=== Creating Compute Resources ===
✓ Mock instance control-plane created (IP: 203.0.113.10)
✓ Mock instance worker-1 created (IP: 203.0.113.11)

✓ Infrastructure applied successfully
```

### 4. Destroy Infrastructure

```bash
./multicloud destroy
```

## Commands

- `multicloud apply <file>` - Create or update infrastructure from YAML file
- `multicloud resources list` - List all resources (networks and compute)
- `multicloud destroy` - Destroy all infrastructure

## Architecture

### Core Components

```
multicloud/
├── cmd/                    # CLI commands
│   ├── root.go            # Root command
│   ├── apply.go           # Apply infrastructure
│   ├── resources.go       # List resources
│   └── destroy.go         # Destroy infrastructure
├── pkg/
│   ├── provider/          # Provider interface and implementations
│   │   ├── provider.go    # Core interfaces
│   │   ├── registry.go    # Provider registry
│   │   └── mock/          # Mock provider
│   ├── spec/              # Infrastructure spec parser
│   ├── config/            # Configuration management
│   └── manager/           # Multi-provider orchestration
└── main.go                # Entry point
```

### Provider Interface

All providers implement the `Provider` interface:

```go
type Provider interface {
    Name() string
    
    // Network operations
    CreateNetwork(ctx context.Context, spec NetworkSpec) (Network, error)
    GetNetwork(ctx context.Context, name string) (Network, error)
    ListNetworks(ctx context.Context) ([]Network, error)
    DeleteNetwork(ctx context.Context, name string) error
    
    // Compute operations
    CreateCompute(ctx context.Context, spec ComputeSpec) (Resource, error)
    GetCompute(ctx context.Context, name string) (Resource, error)
    ListCompute(ctx context.Context) ([]Resource, error)
    DeleteCompute(ctx context.Context, name string) error
    
    Ping(ctx context.Context) error
}
```

### Layered Apply Process

1. **Phase 1: Networks** - All networks are created first
2. **Phase 2: Compute** - Compute resources reference networks by name

This ensures dependencies are resolved correctly.

## Testing

The repository includes a test script:

```bash
./test-workflow.sh
```

This validates:
- Infrastructure creation
- Idempotent applies
- Clean destruction

## Phase 0.5 Achievements

✅ Core provider interface with network and compute abstractions  
✅ Mock provider for testing without cloud APIs  
✅ Provider registry for multi-provider support  
✅ Infrastructure spec parser with validation  
✅ Manager orchestration with layered apply  
✅ CLI with apply, list, and destroy commands  
✅ Configuration management  
✅ Full workflow testing  

## Next Steps: Phase 1

Phase 1 will implement the **Oracle Cloud provider** using Pulumi Automation API:

- Oracle VCN (Virtual Cloud Network) creation
- Subnet, security lists, internet gateway setup
- ARM-based VM provisioning (free tier compatible)
- Integration with Pulumi state management

## Design Documents

See `docs/design/` for detailed design documentation:

- `multicloud-tool-development-guide-mvp.md` - Complete MVP development guide
- `multicloud-tool-supplement-oracle-create-methods.md` - Oracle provider implementation

## Configuration

Default configuration is created at `~/.multicloud/config.yaml`:

```yaml
pulumi:
  project_name: multicloud
  stack: dev
providers:
  mock:
    enabled: true
    settings: {}
  oracle:
    enabled: false
    settings:
      region: uk-london-1
      compartment: YOUR_COMPARTMENT_OCID_HERE
```

## Development

### Prerequisites

- Go 1.21+
- No cloud credentials needed for Phase 0.5 (mock provider)

### Building

```bash
go build -o multicloud
```

### Running Tests

```bash
./test-workflow.sh
```

## License

[Your License Here]
