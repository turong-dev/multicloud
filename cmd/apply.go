package cmd

import (
	"github.com/spf13/cobra"
	"github.com/turong-dev/multicloud/pkg/spec"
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
