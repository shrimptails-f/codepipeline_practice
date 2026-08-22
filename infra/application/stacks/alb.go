package stacks

import (
	_jsii_ "github.com/aws/jsii-runtime-go"

	awscdk "github.com/aws/aws-cdk-go/awscdk/v2"
	awsec2 "github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	awselasticloadbalancingv2 "github.com/aws/aws-cdk-go/awscdk/v2/awselasticloadbalancingv2"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/shrimptails-f/codepipeline_practice/infra/application/config"
	"github.com/shrimptails-f/codepipeline_practice/infra/common"
)

type AlbStack struct {
	awscdk.Stack
	Vpc              awsec2.IVpc
	LoadBalancer     awselasticloadbalancingv2.ApplicationLoadBalancer
	Listener         awselasticloadbalancingv2.ApplicationListener
	TargetGroup      awselasticloadbalancingv2.ApplicationTargetGroup
	GreenTargetGroup awselasticloadbalancingv2.ApplicationTargetGroup
	SecurityGroup    awsec2.SecurityGroup
}

func NewAlbStack(scope constructs.Construct, id string, cfg config.Config, props *awscdk.StackProps) *AlbStack {
	stack := awscdk.NewStack(scope, _jsii_.String(id), props)
	vpc := importNetworkVpc(stack, cfg)

	albSecurityGroup := awsec2.NewSecurityGroup(stack, _jsii_.String("AlbSecurityGroup"), &awsec2.SecurityGroupProps{
		Vpc:               vpc,
		AllowAllOutbound:  _jsii_.Bool(true),
		SecurityGroupName: _jsii_.String(common.ResourceName(cfg.Environment, "alb-sg")),
	})
	albSecurityGroup.AddIngressRule(awsec2.Peer_AnyIpv4(), awsec2.Port_Tcp(_jsii_.Number(common.HTTPPort)), _jsii_.String("allow http"), _jsii_.Bool(false))

	loadBalancer := awselasticloadbalancingv2.NewApplicationLoadBalancer(stack, _jsii_.String("Alb"), &awselasticloadbalancingv2.ApplicationLoadBalancerProps{
		Vpc:              vpc,
		InternetFacing:   _jsii_.Bool(true),
		LoadBalancerName: _jsii_.String(common.ResourceName(cfg.Environment, "alb")),
		SecurityGroup:    albSecurityGroup,
		VpcSubnets: &awsec2.SubnetSelection{
			SubnetType: awsec2.SubnetType_PUBLIC,
		},
	})

	listener := loadBalancer.AddListener(_jsii_.String("HttpListener"), &awselasticloadbalancingv2.BaseApplicationListenerProps{
		Port: _jsii_.Number(common.HTTPPort),
		Open: _jsii_.Bool(true),
	})

	targetGroup := awselasticloadbalancingv2.NewApplicationTargetGroup(stack, _jsii_.String("TargetGroup"), &awselasticloadbalancingv2.ApplicationTargetGroupProps{
		Vpc:        vpc,
		Port:       _jsii_.Number(cfg.ContainerPort),
		Protocol:   awselasticloadbalancingv2.ApplicationProtocol_HTTP,
		TargetType: awselasticloadbalancingv2.TargetType_IP,
		HealthCheck: &awselasticloadbalancingv2.HealthCheck{
			Path: _jsii_.String(cfg.HealthCheckPath),
		},
		TargetGroupName: _jsii_.String(common.ResourceName(cfg.Environment, "tg")),
	})
	greenTargetGroup := awselasticloadbalancingv2.NewApplicationTargetGroup(stack, _jsii_.String("GreenTargetGroup"), &awselasticloadbalancingv2.ApplicationTargetGroupProps{
		Vpc:        vpc,
		Port:       _jsii_.Number(cfg.ContainerPort),
		Protocol:   awselasticloadbalancingv2.ApplicationProtocol_HTTP,
		TargetType: awselasticloadbalancingv2.TargetType_IP,
		HealthCheck: &awselasticloadbalancingv2.HealthCheck{
			Path: _jsii_.String(cfg.HealthCheckPath),
		},
		TargetGroupName: _jsii_.String(common.ResourceName(cfg.Environment, "tg-g")),
	})

	listener.AddTargetGroups(_jsii_.String("DefaultTargetGroup"), &awselasticloadbalancingv2.AddApplicationTargetGroupsProps{
		TargetGroups: &[]awselasticloadbalancingv2.IApplicationTargetGroup{targetGroup},
	})

	awscdk.NewCfnOutput(stack, _jsii_.String("AlbDnsName"), &awscdk.CfnOutputProps{
		Value: loadBalancer.LoadBalancerDnsName(),
	})

	return &AlbStack{
		Stack:            stack,
		Vpc:              vpc,
		LoadBalancer:     loadBalancer,
		Listener:         listener,
		TargetGroup:      targetGroup,
		GreenTargetGroup: greenTargetGroup,
		SecurityGroup:    albSecurityGroup,
	}
}

func importNetworkVpc(scope constructs.Construct, cfg config.Config) awsec2.IVpc {
	return awsec2.Vpc_FromVpcAttributes(
		scope,
		_jsii_.String(common.ResourceName(cfg.Environment, "imported-vpc")),
		&awsec2.VpcAttributes{
			VpcId: awscdk.Fn_ImportValue(_jsii_.String(common.ExportName(cfg.Environment, "vpc-id"))),
			AvailabilityZones: &[]*string{
				awscdk.Fn_ImportValue(_jsii_.String(common.ExportName(cfg.Environment, "public-subnet-1-az"))),
				awscdk.Fn_ImportValue(_jsii_.String(common.ExportName(cfg.Environment, "public-subnet-2-az"))),
			},
			PublicSubnetIds: &[]*string{
				awscdk.Fn_ImportValue(_jsii_.String(common.ExportName(cfg.Environment, "public-subnet-1-id"))),
				awscdk.Fn_ImportValue(_jsii_.String(common.ExportName(cfg.Environment, "public-subnet-2-id"))),
			},
		},
	)
}
