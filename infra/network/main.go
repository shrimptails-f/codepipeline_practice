package main

import (
	"log"

	_jsii_ "github.com/aws/jsii-runtime-go"

	awscdk "github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/shrimptails-f/codepipeline_practice/infra/common"
	"github.com/shrimptails-f/codepipeline_practice/infra/network/config"
	"github.com/shrimptails-f/codepipeline_practice/infra/network/stacks"
)

func main() {
	defer _jsii_.Close()

	cfg, err := config.Load(common.EnvironmentDev.String())
	if err != nil {
		log.Fatal(err)
	}

	app := awscdk.NewApp(nil)
	stackProps := stackProps(cfg.AccountID, cfg.Region)

	networkStack, err := stacks.NewNetworkStack(
		app,
		common.ResourceName(cfg.Environment, "network-stack"),
		cfg,
		stackProps,
	)
	if err != nil {
		log.Fatal(err)
	}

	ecrStack := stacks.NewEcrStack(
		app,
		common.ResourceName(cfg.Environment, "ecr-stack"),
		cfg,
		stackProps,
	)

	ecrStack.AddDependency(networkStack.Stack, nil)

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
