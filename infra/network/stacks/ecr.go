package stacks

import (
	_jsii_ "github.com/aws/jsii-runtime-go"

	awscdk "github.com/aws/aws-cdk-go/awscdk/v2"
	awsecr "github.com/aws/aws-cdk-go/awscdk/v2/awsecr"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/shrimptails-f/codepipeline_practice/infra/common"
	networkconfig "github.com/shrimptails-f/codepipeline_practice/infra/network/config"
)

type EcrStack struct {
	awscdk.Stack
	Repository awsecr.Repository
}

func NewEcrStack(scope constructs.Construct, id string, cfg networkconfig.Config, props *awscdk.StackProps) *EcrStack {
	stack := awscdk.NewStack(scope, _jsii_.String(id), props)

	repository := awsecr.NewRepository(stack, _jsii_.String("Repository"), &awsecr.RepositoryProps{
		RepositoryName:     _jsii_.String(cfg.RepositoryName),
		ImageScanOnPush:    _jsii_.Bool(true),
		ImageTagMutability: awsecr.TagMutability_MUTABLE,
		RemovalPolicy:      awscdk.RemovalPolicy_DESTROY,
		EmptyOnDelete:      _jsii_.Bool(true),
	})

	awscdk.NewCfnOutput(stack, _jsii_.String("RepositoryName"), &awscdk.CfnOutputProps{
		Value:      repository.RepositoryName(),
		ExportName: _jsii_.String(common.ExportName(cfg.Environment, "ecr-repository-name")),
	})

	awscdk.NewCfnOutput(stack, _jsii_.String("RepositoryArn"), &awscdk.CfnOutputProps{
		Value:      repository.RepositoryArn(),
		ExportName: _jsii_.String(common.ExportName(cfg.Environment, "ecr-repository-arn")),
	})

	awscdk.NewCfnOutput(stack, _jsii_.String("RepositoryUri"), &awscdk.CfnOutputProps{
		Value:      repository.RepositoryUri(),
		ExportName: _jsii_.String(common.ExportName(cfg.Environment, "ecr-repository-uri")),
	})

	return &EcrStack{
		Stack:      stack,
		Repository: repository,
	}
}
