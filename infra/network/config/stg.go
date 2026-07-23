package config

import (
	"os"

	"github.com/shrimptails-f/codepipeline_practice/infra/common"
)

func stgConfig() Config {
	return Config{
		Environment:    common.EnvironmentStg.String(),
		AccountID:      os.Getenv("CDK_DEFAULT_ACCOUNT"),
		Region:         os.Getenv("CDK_DEFAULT_REGION"),
		VpcCIDR:        "10.1.0.0/16",
		MaxAZs:         2,
		PublicCidrMask: 24,
		RepositoryName: repositoryName(common.EnvironmentStg.String()),
		BootstrapTag:   "initial",
	}
}
