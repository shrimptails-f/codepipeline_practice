package constructs

import (
	_jsii_ "github.com/aws/jsii-runtime-go"

	awscdk "github.com/aws/aws-cdk-go/awscdk/v2"
	awsec2 "github.com/aws/aws-cdk-go/awscdk/v2/awsec2"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/shrimptails-f/codepipeline_practice/infra/common"
	"github.com/shrimptails-f/codepipeline_practice/infra/network/config"
)

func NewVpc(scope constructs.Construct, id string, cfg config.Config) awsec2.Vpc {
	vpc := awsec2.NewVpc(scope, _jsii_.String(id), &awsec2.VpcProps{
		VpcName:     _jsii_.String(common.ResourceName(cfg.Environment, "vpc")),
		IpAddresses: awsec2.IpAddresses_Cidr(_jsii_.String(cfg.VpcCIDR)),
		MaxAzs:      _jsii_.Number(cfg.MaxAZs),
		NatGateways: _jsii_.Number(0),
		SubnetConfiguration: &[]*awsec2.SubnetConfiguration{
			{
				Name:       _jsii_.String("public"),
				SubnetType: awsec2.SubnetType_PUBLIC,
				CidrMask:   _jsii_.Number(cfg.PublicCidrMask),
			},
		},
		RestrictDefaultSecurityGroup: _jsii_.Bool(false),
	})

	awscdk.Tags_Of(vpc).Add(
		_jsii_.String("Name"),
		_jsii_.String(common.ResourceName(cfg.Environment, "vpc")),
		nil,
	)

	return vpc
}
