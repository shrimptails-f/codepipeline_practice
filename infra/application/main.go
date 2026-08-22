package main

import (
	"log"

	_jsii_ "github.com/aws/jsii-runtime-go"

	awscdk "github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/shrimptails-f/codepipeline_practice/infra/application/config"
	"github.com/shrimptails-f/codepipeline_practice/infra/application/stacks"
	"github.com/shrimptails-f/codepipeline_practice/infra/common"
)

func main() {
	defer _jsii_.Close()

	cfg, err := config.Load(common.EnvironmentDev.String())
	if err != nil {
		log.Fatal(err)
	}

	app := awscdk.NewApp(nil)
	stackProps := stackProps(cfg.AccountID, cfg.Region)

	albStack := stacks.NewAlbStack(
		app,
		common.ResourceName(cfg.Environment, "alb-stack"),
		cfg,
		stackProps,
	)

	ecsStack := stacks.NewEcsStack(
		app,
		common.ResourceName(cfg.Environment, "ecs-stack"),
		cfg,
		albStack,
		stackProps,
	)
	ecsStack.AddDependency(albStack.Stack, nil)

	pipelineStack := stacks.NewPipelineStack(
		app,
		common.ResourceName(cfg.Environment, "pipeline-stack"),
		cfg,
		ecsStack,
		albStack,
		stackProps,
	)
	pipelineStack.AddDependency(ecsStack.Stack, nil)

	app.Synth(nil)
}

func stackProps(accountID, region string) *awscdk.StackProps {
	if accountID == "" || region == "" {
		return nil
	}

	return &awscdk.StackProps{
		Env: env(accountID, region),
	}
}

func env(accountID, region string) *awscdk.Environment {
	return &awscdk.Environment{
		Account: _jsii_.String(accountID),
		Region:  _jsii_.String(region),
	}
}
