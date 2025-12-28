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

	// Check if config file exists
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		return createDefaultConfig(configFile)
	}

	viper.SetConfigFile(configFile)
	viper.SetConfigType("yaml")

	// Read config
	if err := viper.ReadInConfig(); err != nil {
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
			"mock": {
				Enabled:  true,
				Settings: map[string]interface{}{},
			},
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
	fmt.Println("Mock provider is enabled by default for testing")

	return cfg, nil
}
