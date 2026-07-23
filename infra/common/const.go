package common

import "fmt"

const (
	ProjectName            = "codepipeline_practice"
	ProjectResourceName    = "codepipeline-practice"
	GitHubRepositoryURL    = "https://github.com/shrimptails-f/codepipeline_practice"
	GitHubRepositoryOwner  = "shrimptails-f"
	GitHubRepositoryName   = "codepipeline_practice"
	DevBranch              = "develop"
	StgBranch              = "stage"
	AppContainerName       = "app"
	HTTPPort               = 80
)

func ResourceName(environment, resource string) string {
	return fmt.Sprintf("%s-%s-%s", environment, ProjectResourceName, resource)
}

func ExportName(environment, resource string) string {
	return ResourceName(environment, resource)
}
