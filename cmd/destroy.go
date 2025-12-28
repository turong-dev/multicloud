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
