package stacks

import (
	"fmt"

	_jsii_ "github.com/aws/jsii-runtime-go"

	awscdk "github.com/aws/aws-cdk-go/awscdk/v2"
	awscodebuild "github.com/aws/aws-cdk-go/awscdk/v2/awscodebuild"
	awscodepipeline "github.com/aws/aws-cdk-go/awscdk/v2/awscodepipeline"
	awscodepipelineactions "github.com/aws/aws-cdk-go/awscdk/v2/awscodepipelineactions"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/shrimptails-f/codepipeline_practice/infra/application/config"
	"github.com/shrimptails-f/codepipeline_practice/infra/common"
)

type PipelineStack struct {
	awscdk.Stack
	Pipeline awscodepipeline.Pipeline
}

func NewPipelineStack(scope constructs.Construct, id string, cfg config.Config, ecsStack *EcsStack, props *awscdk.StackProps) *PipelineStack {
	stack := awscdk.NewStack(scope, _jsii_.String(id), props)

	sourceOutput := awscodepipeline.NewArtifact(_jsii_.String("SourceOutput"), nil)
	buildOutput := awscodepipeline.NewArtifact(_jsii_.String("BuildOutput"), nil)
	imageDefinitionsCommand := fmt.Sprintf(
		"printf '[{\"name\":\"%s\",\"imageUri\":\"%%s\"}]' $AWS_ACCOUNT_ID.dkr.ecr.$AWS_REGION.amazonaws.com/$IMAGE_REPO_NAME:$IMAGE_TAG > imagedefinitions.json",
		common.AppContainerName,
	)
	buildSpecObject := map[string]interface{}{
		"version": "0.2",
		"phases": map[string]interface{}{
			"pre_build": map[string]interface{}{
				"commands": []string{
					"echo Logging in to Amazon ECR...",
					"aws ecr get-login-password --region $AWS_REGION | docker login --username AWS --password-stdin $AWS_ACCOUNT_ID.dkr.ecr.$AWS_REGION.amazonaws.com",
					"COMMIT_HASH=$(echo $CODEBUILD_RESOLVED_SOURCE_VERSION | cut -c 1-7)",
					"export IMAGE_TAG=${COMMIT_HASH:=latest}",
				},
			},
			"build": map[string]interface{}{
				"commands": []string{
					"echo Build started on `date`",
					"docker build -t $IMAGE_REPO_NAME:$IMAGE_TAG .",
					"docker tag $IMAGE_REPO_NAME:$IMAGE_TAG $AWS_ACCOUNT_ID.dkr.ecr.$AWS_REGION.amazonaws.com/$IMAGE_REPO_NAME:$IMAGE_TAG",
					"docker tag $IMAGE_REPO_NAME:$IMAGE_TAG $AWS_ACCOUNT_ID.dkr.ecr.$AWS_REGION.amazonaws.com/$IMAGE_REPO_NAME:latest",
				},
			},
			"post_build": map[string]interface{}{
				"commands": []string{
					"echo Build completed on `date`",
					"docker push $AWS_ACCOUNT_ID.dkr.ecr.$AWS_REGION.amazonaws.com/$IMAGE_REPO_NAME:$IMAGE_TAG",
					"docker push $AWS_ACCOUNT_ID.dkr.ecr.$AWS_REGION.amazonaws.com/$IMAGE_REPO_NAME:latest",
					imageDefinitionsCommand,
				},
			},
		},
		"artifacts": map[string]interface{}{
			"files": []string{"imagedefinitions.json"},
		},
	}

	project := awscodebuild.NewPipelineProject(stack, _jsii_.String("Project"), &awscodebuild.PipelineProjectProps{
		ProjectName: _jsii_.String(common.ResourceName(cfg.Environment, "build")),
		Environment: &awscodebuild.BuildEnvironment{
			BuildImage: awscodebuild.LinuxBuildImage_STANDARD_7_0(),
			Privileged: _jsii_.Bool(true),
		},
		EnvironmentVariables: &map[string]*awscodebuild.BuildEnvironmentVariable{
			"AWS_ACCOUNT_ID": {
				Value: _jsii_.String(cfg.AccountID),
			},
			"AWS_REGION": {
				Value: _jsii_.String(cfg.Region),
			},
			"IMAGE_REPO_NAME": {
				Value: ecsStack.Repository.RepositoryName(),
			},
			"IMAGE_TAG": {
				Value: _jsii_.String("latest"),
			},
		},
		BuildSpec: awscodebuild.BuildSpec_FromObject(&buildSpecObject),
	})

	ecsStack.Repository.GrantPullPush(project)

	pipeline := awscodepipeline.NewPipeline(stack, _jsii_.String("Pipeline"), &awscodepipeline.PipelineProps{
		PipelineName: _jsii_.String(common.ResourceName(cfg.Environment, "pipeline")),
	})

	pipeline.AddStage(&awscodepipeline.StageOptions{
		StageName: _jsii_.String("Source"),
		Actions: &[]awscodepipeline.IAction{
			awscodepipelineactions.NewCodeStarConnectionsSourceAction(&awscodepipelineactions.CodeStarConnectionsSourceActionProps{
				ActionName:    _jsii_.String("GitHubSource"),
				ConnectionArn: _jsii_.String(cfg.ConnectionArn),
				Owner:         _jsii_.String(cfg.RepositoryOwner),
				Repo:          _jsii_.String(cfg.RepositoryName),
				Branch:        _jsii_.String(cfg.RepositoryBranch),
				Output:        sourceOutput,
			}),
		},
	})

	pipeline.AddStage(&awscodepipeline.StageOptions{
		StageName: _jsii_.String("Build"),
		Actions: &[]awscodepipeline.IAction{
			awscodepipelineactions.NewCodeBuildAction(&awscodepipelineactions.CodeBuildActionProps{
				ActionName: _jsii_.String("DockerBuild"),
				Project:    project,
				Input:      sourceOutput,
				Outputs:    &[]awscodepipeline.Artifact{buildOutput},
			}),
		},
	})

	pipeline.AddStage(&awscodepipeline.StageOptions{
		StageName: _jsii_.String("Deploy"),
		Actions: &[]awscodepipeline.IAction{
			awscodepipelineactions.NewEcsDeployAction(&awscodepipelineactions.EcsDeployActionProps{
				ActionName: _jsii_.String("EcsDeploy"),
				Service:    ecsStack.Service,
				Input:      buildOutput,
			}),
		},
	})

	return &PipelineStack{
		Stack:    stack,
		Pipeline: pipeline,
	}
}
