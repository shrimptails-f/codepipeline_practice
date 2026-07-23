package stacks

import (
	"fmt"

	_jsii_ "github.com/aws/jsii-runtime-go"

	awscdk "github.com/aws/aws-cdk-go/awscdk/v2"
	awsec2 "github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/shrimptails-f/codepipeline_practice/infra/common"
	networkconfig "github.com/shrimptails-f/codepipeline_practice/infra/network/config"
	networkconstructs "github.com/shrimptails-f/codepipeline_practice/infra/network/constructs"
)

type NetworkStack struct {
	awscdk.Stack
	Vpc awsec2.Vpc
}

func NewNetworkStack(scope constructs.Construct, id string, cfg networkconfig.Config, props *awscdk.StackProps) (*NetworkStack, error) {
	stack := awscdk.NewStack(scope, _jsii_.String(id), props)
	vpc := networkconstructs.NewVpc(stack, "Vpc", cfg)

	publicSubnets := vpc.PublicSubnets()
	if len(*publicSubnets) < 2 {
		return nil, fmt.Errorf("at least two public subnets are required")
	}

	awscdk.NewCfnOutput(stack, _jsii_.String("VpcId"), &awscdk.CfnOutputProps{
		Value:      vpc.VpcId(),
		ExportName: _jsii_.String(common.ExportName(cfg.Environment, "vpc-id")),
	})

	awscdk.NewCfnOutput(stack, _jsii_.String("PublicSubnet1Id"), &awscdk.CfnOutputProps{
		Value:      (*publicSubnets)[0].SubnetId(),
		ExportName: _jsii_.String(common.ExportName(cfg.Environment, "public-subnet-1-id")),
	})

	awscdk.NewCfnOutput(stack, _jsii_.String("PublicSubnet2Id"), &awscdk.CfnOutputProps{
		Value:      (*publicSubnets)[1].SubnetId(),
		ExportName: _jsii_.String(common.ExportName(cfg.Environment, "public-subnet-2-id")),
	})

	awscdk.NewCfnOutput(stack, _jsii_.String("PublicSubnet1Az"), &awscdk.CfnOutputProps{
		Value:      (*publicSubnets)[0].AvailabilityZone(),
		ExportName: _jsii_.String(common.ExportName(cfg.Environment, "public-subnet-1-az")),
	})

	awscdk.NewCfnOutput(stack, _jsii_.String("PublicSubnet2Az"), &awscdk.CfnOutputProps{
		Value:      (*publicSubnets)[1].AvailabilityZone(),
		ExportName: _jsii_.String(common.ExportName(cfg.Environment, "public-subnet-2-az")),
	})

	return &NetworkStack{
		Stack: stack,
		Vpc:   vpc,
	}, nil
}
