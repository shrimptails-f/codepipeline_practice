package config

import (
	"fmt"

	"github.com/shrimptails-f/codepipeline_practice/infra/common"
)

type Config struct {
	Environment    string
	AccountID      string
	Region         string
	VpcCIDR        string
	MaxAZs         float64
	PublicCidrMask float64
	RepositoryName string
	BootstrapTag   string
}

func (c Config) Validate() error {
	if c.Environment == "" {
		return fmt.Errorf("environment is required")
	}
	if c.VpcCIDR == "" {
		return fmt.Errorf("vpc cidr is required")
	}
	if c.MaxAZs < 2 {
		return fmt.Errorf("max azs must be at least 2")
	}
	if c.RepositoryName == "" {
		return fmt.Errorf("repository name is required")
	}
	if c.BootstrapTag == "" {
		return fmt.Errorf("bootstrap tag is required")
	}

	return nil
}

func repositoryName(environment string) string {
	return common.ResourceName(environment, "app")
}
