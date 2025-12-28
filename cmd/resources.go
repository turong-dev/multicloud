package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var resourcesCmd = &cobra.Command{
	Use:   "resources",
	Short: "Manage resources",
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all resources",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()

		// List networks
		networks, err := mgr.ListNetworks(ctx)
		if err != nil {
			return err
		}

		// List compute
		compute, err := mgr.ListCompute(ctx)
		if err != nil {
			return err
		}

		// Display networks
		if len(networks) > 0 {
			fmt.Println("\n=== Networks ===")
			fmt.Printf("%-20s %-15s %-20s\n", "NAME", "PROVIDER", "CIDR")
			fmt.Println("---------------------------------------------------")
			for _, net := range networks {
				fmt.Printf("%-20s %-15s %-20s\n", net.Name(), net.Provider(), net.CIDR())
			}
		}

		// Display compute
		if len(compute) > 0 {
			fmt.Println("\n=== Compute ===")
			fmt.Printf("%-20s %-15s %-15s %-20s\n", "NAME", "PROVIDER", "NETWORK", "PUBLIC IP")
			fmt.Println("----------------------------------------------------------------------")
			for _, res := range compute {
				publicIP := "-"
				if md := res.Metadata(); md != nil {
					if ip, ok := md["public_ip"].(string); ok {
						publicIP = ip
					}
				}
				fmt.Printf("%-20s %-15s %-15s %-20s\n",
					res.Name(), res.Provider(), res.NetworkName(), publicIP)
			}
		}

		if len(networks) == 0 && len(compute) == 0 {
			fmt.Println("No resources found")
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(resourcesCmd)
	resourcesCmd.AddCommand(listCmd)
}
