package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/turong-dev/multicloud/pkg/config"
	"github.com/turong-dev/multicloud/pkg/manager"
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
