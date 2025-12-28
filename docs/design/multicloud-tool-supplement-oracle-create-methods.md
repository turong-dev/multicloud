# Multi-Cloud Tool - Oracle Provider Create/Update/Delete Implementation

This supplement provides the complete implementation of the Create, Update, Delete, and Plan methods for the Oracle provider. Add these methods to your `pkg/provider/oracle/oracle.go` file after the Ping method.

## Complete Oracle Provider with Lifecycle Methods

```go
// pkg/provider/oracle/oracle.go

package oracle

import (
    "context"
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

// List retrieves all Oracle resources from Pulumi state
func (p *OracleProvider) List(ctx context.Context, filters ...provider.Filter) ([]provider.Resource, error) {
    outputs, err := p.backend.GetOutputs(ctx)
    if err != nil {
        return nil, fmt.Errorf("failed to get outputs: %w", err)
    }
    
    return p.parseResources(outputs, filters)
}

// Get retrieves a specific Oracle resource by ID
func (p *OracleProvider) Get(ctx context.Context, id string) (provider.Resource, error) {
    resources, err := p.List(ctx)
    if err != nil {
        return nil, err
    }
    
    for _, r := range resources {
        if r.ID() == id || r.Name() == id {
            return r, nil
        }
    }
    
    return nil, fmt.Errorf("resource not found: %s", id)
}

// Create provisions a new Oracle instance using Pulumi Automation API
func (p *OracleProvider) Create(ctx context.Context, spec provider.ResourceSpec) (provider.Resource, error) {
    // Build a Pulumi program dynamically based on the spec
    program := p.buildProgramForCreate(spec)
    
    // Set the program in the backend
    p.backend.SetProgram(program)
    
    // Execute the creation via Pulumi
    fmt.Printf("Creating %s...\n", spec.Name)
    _, err := p.backend.Up(ctx)
    if err != nil {
        return nil, fmt.Errorf("failed to create resource: %w", err)
    }
    
    fmt.Printf("✓ %s created successfully\n", spec.Name)
    
    // Retrieve and return the created resource
    return p.Get(ctx, spec.Name)
}

// Update modifies an existing Oracle instance
func (p *OracleProvider) Update(ctx context.Context, id string, spec provider.ResourceSpec) (provider.Resource, error) {
    // Pulumi handles updates automatically by comparing desired state (spec)
    // with current state. We just need to set the program and run Up.
    program := p.buildProgramForCreate(spec)
    
    p.backend.SetProgram(program)
    
    fmt.Printf("Updating %s...\n", spec.Name)
    _, err := p.backend.Up(ctx)
    if err != nil {
        return nil, fmt.Errorf("failed to update resource: %w", err)
    }
    
    fmt.Printf("✓ %s updated successfully\n", spec.Name)
    
    return p.Get(ctx, id)
}

// Delete removes an Oracle instance
func (p *OracleProvider) Delete(ctx context.Context, id string) error {
    // For Phase 1: Simple destroy all approach
    // Phase 4+ will implement selective deletion by rebuilding the program
    // without the specified resource
    
    fmt.Printf("Destroying resources...\n")
    err := p.backend.Destroy(ctx)
    if err != nil {
        return fmt.Errorf("failed to destroy resource: %w", err)
    }
    
    fmt.Printf("✓ Resources destroyed successfully\n")
    return nil
}

// Plan shows what changes would be made without applying them
func (p *OracleProvider) Plan(ctx context.Context, spec provider.ResourceSpec) (*provider.Plan, error) {
    program := p.buildProgramForCreate(spec)
    p.backend.SetProgram(program)
    
    // Pulumi's Preview shows the plan
    fmt.Printf("Planning changes for %s...\n", spec.Name)
    err := p.backend.Preview(ctx)
    if err != nil {
        return nil, err
    }
    
    // In Phase 1, we return a basic plan structure
    // Later phases can parse Pulumi's preview output for detailed changes
    return &provider.Plan{
        Action:   provider.PlanActionCreate,
        Resource: spec,
        Changes:  []provider.Change{},
    }, nil
}

// Ping verifies the provider can connect to Pulumi state
func (p *OracleProvider) Ping(ctx context.Context) error {
    _, err := p.backend.GetOutputs(ctx)
    return err
}

// buildProgramForCreate generates a Pulumi program from a ResourceSpec
func (p *OracleProvider) buildProgramForCreate(spec provider.ResourceSpec) pulumi.RunFunc {
    return func(ctx *pulumi.Context) error {
        // Extract configuration from spec
        shape, ok := spec.Config["shape"].(string)
        if !ok {
            return fmt.Errorf("shape is required and must be a string")
        }
        
        ocpus, ok := spec.Config["ocpus"].(float64)
        if !ok {
            return fmt.Errorf("ocpus is required and must be a number")
        }
        
        memoryGB, ok := spec.Config["memory_gb"].(float64)
        if !ok {
            return fmt.Errorf("memory_gb is required and must be a number")
        }
        
        // Create VCN (Virtual Cloud Network)
        vcn, err := core.NewVcn(ctx, "multicloud-vcn", &core.VcnArgs{
            CompartmentId: pulumi.String(p.compartment),
            CidrBlock:     pulumi.String("10.0.0.0/16"),
            DisplayName:   pulumi.String("multicloud-vcn"),
        })
        if err != nil {
            return fmt.Errorf("failed to create VCN: %w", err)
        }
        
        // Create Internet Gateway
        igw, err := core.NewInternetGateway(ctx, "multicloud-igw", &core.InternetGatewayArgs{
            CompartmentId: pulumi.String(p.compartment),
            VcnId:         vcn.ID(),
            DisplayName:   pulumi.String("multicloud-igw"),
            Enabled:       pulumi.Bool(true),
        })
        if err != nil {
            return fmt.Errorf("failed to create internet gateway: %w", err)
        }
        
        // Create Route Table
        routeTable, err := core.NewRouteTable(ctx, "multicloud-rt", &core.RouteTableArgs{
            CompartmentId: pulumi.String(p.compartment),
            VcnId:         vcn.ID(),
            DisplayName:   pulumi.String("multicloud-rt"),
            RouteRules: core.RouteTableRouteRuleArray{
                &core.RouteTableRouteRuleArgs{
                    NetworkEntityId: igw.ID(),
                    Destination:     pulumi.String("0.0.0.0/0"),
                },
            },
        })
        if err != nil {
            return fmt.Errorf("failed to create route table: %w", err)
        }
        
        // Create Subnet
        subnet, err := core.NewSubnet(ctx, "multicloud-subnet", &core.SubnetArgs{
            CompartmentId: pulumi.String(p.compartment),
            VcnId:         vcn.ID(),
            CidrBlock:     pulumi.String("10.0.1.0/24"),
            DisplayName:   pulumi.String("multicloud-subnet"),
            RouteTableId:  routeTable.ID(),
        })
        if err != nil {
            return fmt.Errorf("failed to create subnet: %w", err)
        }
        
        // Create Security List
        _, err = core.NewSecurityList(ctx, "multicloud-seclist", &core.SecurityListArgs{
            CompartmentId: pulumi.String(p.compartment),
            VcnId:         vcn.ID(),
            DisplayName:   pulumi.String("multicloud-seclist"),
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
                // Kubernetes API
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
        
        // Read SSH public key from user's home directory
        sshKeyPath := os.ExpandEnv("$HOME/.ssh/id_rsa.pub")
        sshKey, err := os.ReadFile(sshKeyPath)
        if err != nil {
            return fmt.Errorf("failed to read SSH key from %s: %w", sshKeyPath, err)
        }
        
        // Create the instance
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
                SubnetId:       subnet.ID(),
                AssignPublicIp: pulumi.Bool(true),
            },
            Metadata: pulumi.StringMap{
                "ssh_authorized_keys": pulumi.String(string(sshKey)),
            },
        })
        if err != nil {
            return fmt.Errorf("failed to create instance: %w", err)
        }
        
        // Export instance details - Pulumi state stores this
        ctx.Export("oracle_instances", pulumi.Map{
            spec.Name: pulumi.Map{
                "id":        instance.ID(),
                "public_ip": instance.PublicIp,
                "state":     instance.State,
                "shape":     instance.Shape,
            },
        })
        
        return nil
    }
}

// parseResources converts Pulumi outputs to Resource interface
func (p *OracleProvider) parseResources(outputs auto.OutputMap, filters []provider.Filter) ([]provider.Resource, error) {
    var resources []provider.Resource
    
    // Look for oracle_instances in outputs
    oracleOutputs, ok := outputs["oracle_instances"]
    if !ok {
        return resources, nil // No Oracle resources yet
    }
    
    // Parse the output map
    instancesMap, ok := oracleOutputs.Value.(map[string]interface{})
    if !ok {
        return nil, fmt.Errorf("unexpected oracle_instances format")
    }
    
    for name, data := range instancesMap {
        dataMap, ok := data.(map[string]interface{})
        if !ok {
            continue
        }
        
        instance := p.parseInstance(name, dataMap)
        
        if matchesFilters(instance, filters) {
            resources = append(resources, instance)
        }
    }
    
    return resources, nil
}

func (p *OracleProvider) parseInstance(name string, data map[string]interface{}) *OracleInstance {
    return &OracleInstance{
        id:       getString(data, "id"),
        name:     name,
        publicIP: getString(data, "public_ip"),
        state:    getString(data, "state"),
        shape:    getString(data, "shape"),
        provider: "oracle",
    }
}

func getString(data map[string]interface{}, key string) string {
    if val, ok := data[key]; ok {
        if str, ok := val.(string); ok {
            return str
        }
    }
    return ""
}

func matchesFilters(r provider.Resource, filters []provider.Filter) bool {
    if len(filters) == 0 {
        return true
    }
    
    metadata := r.Metadata()
    for _, f := range filters {
        if val, ok := metadata[f.Key]; !ok || val != f.Value {
            return false
        }
    }
    
    return true
}
```

## Usage Example

With these methods implemented, you can now use your multicloud tool to create Oracle instances:

### 1. Create infrastructure.yaml

```yaml
apiVersion: multicloud/v1
kind: Infrastructure
metadata:
  name: my-setup
spec:
  resources:
    - name: oracle-cp
      provider: oracle
      type: vm
      config:
        shape: VM.Standard.A1.Flex
        ocpus: 2
        memory_gb: 12
```

### 2. Apply the infrastructure

```bash
multicloud apply infrastructure.yaml
```

This will:
1. Parse your infrastructure.yaml
2. Call OracleProvider.Create() with the spec
3. Build a Pulumi program dynamically
4. Execute Pulumi Up via Automation API
5. Return the created resource

### 3. List resources

```bash
multicloud resources list
```

Output:
```
NAME        PROVIDER  TYPE  STATUS   ID
oracle-cp   oracle    vm    running  ocid1.instance.oc1...
```

### 4. Destroy resources

```bash
multicloud destroy oracle-cp
```

## Key Learning Points

**1. Dynamic Pulumi Programs:**
The `buildProgramForCreate` method shows how to generate Pulumi programs programmatically based on user specs.

**2. Pulumi Automation API:**
- `SetProgram()` - Sets the infrastructure code to execute
- `Up()` - Creates/updates resources
- `Preview()` - Shows planned changes
- `Destroy()` - Removes resources
- `GetOutputs()` - Reads state

**3. Resource Lifecycle:**
- Create: Build program → SetProgram → Up → Get resource from state
- Update: Same as Create (Pulumi diffs automatically)
- Delete: Call Destroy (Phase 1 destroys all, later phases selective)
- Plan: SetProgram → Preview

**4. State Management:**
Pulumi handles all state. Your tool just:
- Defines what you want (via the Pulumi program)
- Reads what exists (via GetOutputs)

## Next Steps

1. Implement the apply command (cmd/apply.go) to call these methods
2. Add the Manager orchestration to handle the workflow
3. Test with a real Oracle Cloud account
4. Move to Phase 2 to add WireGuard and SSH capabilities

## Questions to Explore with Claude Code

- "How does Pulumi detect changes between runs?"
- "What happens if Up fails halfway through?"
- "How can we implement selective deletion instead of destroying everything?"
- "Can we run multiple Up operations in parallel?"
