package config

import (
	"os"

	"github.com/shrimptails-f/codepipeline_practice/infra/common"
)

func devConfig() Config {
	return Config{
		Environment:    common.EnvironmentDev.String(),
		AccountID:      os.Getenv("CDK_DEFAULT_ACCOUNT"),
		Region:         os.Getenv("CDK_DEFAULT_REGION"),
		VpcCIDR:        "10.0.0.0/16",
		MaxAZs:         2,
		PublicCidrMask: 24,
		RepositoryName: repositoryName(common.EnvironmentDev.String()),
		BootstrapTag:   "initial",
	}
}
