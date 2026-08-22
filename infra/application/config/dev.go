package config

import (
	"os"

	"github.com/shrimptails-f/codepipeline_practice/infra/common"
)

func devConfig() Config {
	return Config{
		Environment:       common.EnvironmentDev.String(),
		AccountID:         os.Getenv("CDK_DEFAULT_ACCOUNT"),
		Region:            os.Getenv("CDK_DEFAULT_REGION"),
		ConnectionArn:     connectionArnFromEnv(),
		RepositoryOwner:   githubOwner(),
		RepositoryName:    githubRepositoryName(),
		RepositoryBranch:  common.DevBranch,
		ContainerPort:     common.HTTPPort,
		DesiredCount:      1,
		TaskCPU:           1024,
		TaskMemoryMiB:     2048,
		HealthCheckPath:   "/",
		BootstrapImageTag: "real",
	}
}
