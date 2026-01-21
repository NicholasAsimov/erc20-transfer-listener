package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	Ethereum EthereumConfig
	GRPC     GRPCConfig
	Data     DataConfig
}

type EthereumConfig struct {
	WSURL        string
	TokenAddress string
}

type GRPCConfig struct {
	Port int
}

type DataConfig struct {
	Path string
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath(".")

	// Set defaults
	viper.SetDefault("ethereum.wsurl", "ws://localhost:8545")
	viper.SetDefault("ethereum.tokenaddress", "0xdAC17F958D2ee523a2206206994597C13D831ec7")
	viper.SetDefault("grpc.port", 50051)
	viper.SetDefault("data.path", "./data")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config: %w", err)
		}
		// Config file not found; use defaults
	}

	cfg := &Config{
		Ethereum: EthereumConfig{
			WSURL:        viper.GetString("ethereum.wsurl"),
			TokenAddress: viper.GetString("ethereum.tokenaddress"),
		},
		GRPC: GRPCConfig{
			Port: viper.GetInt("grpc.port"),
		},
		Data: DataConfig{
			Path: viper.GetString("data.path"),
		},
	}

	return cfg, nil
}
