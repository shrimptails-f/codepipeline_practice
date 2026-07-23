package config

import (
	"fmt"

	"github.com/shrimptails-f/codepipeline_practice/infra/common"
)

type Config struct {
	Environment       string
	AccountID         string
	Region            string
	ConnectionArn     string
	RepositoryOwner   string
	RepositoryName    string
	RepositoryBranch  string
	ContainerPort     float64
	DesiredCount      float64
	TaskCPU           float64
	TaskMemoryMiB     float64
	HealthCheckPath   string
	BootstrapImageTag string
}

func (c Config) Validate() error {
	if c.Environment == "" {
		return fmt.Errorf("environment is required")
	}
	if c.RepositoryOwner == "" || c.RepositoryName == "" {
		return fmt.Errorf("github repository is required")
	}
	if c.RepositoryBranch == "" {
		return fmt.Errorf("github branch is required")
	}
	if c.ContainerPort <= 0 {
		return fmt.Errorf("container port must be positive")
	}
	if c.TaskCPU <= 0 || c.TaskMemoryMiB <= 0 {
		return fmt.Errorf("task cpu and memory are required")
	}
	if c.BootstrapImageTag == "" {
		return fmt.Errorf("bootstrap image tag is required")
	}

	return nil
}

func connectionArnFromEnv() string {
	if value := getenv("CODEPIPELINE_CONNECTION_ARN"); value != "" {
		return value
	}

	return "arn:aws:codestar-connections:ap-northeast-1:123456789012:connection/replace-me"
}

func githubOwner() string {
	return common.GitHubRepositoryOwner
}

func githubRepositoryName() string {
	return common.GitHubRepositoryName
}
