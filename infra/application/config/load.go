package config

import (
	"fmt"
	"os"
)

func Load(environment string) (Config, error) {
	var cfg Config

	switch environment {
	case "dev":
		cfg = devConfig()
	case "stg":
		cfg = stgConfig()
	default:
		return Config{}, fmt.Errorf("unsupported environment: %s", environment)
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func getenv(key string) string {
	return os.Getenv(key)
}
