package stacks

import (
	_jsii_ "github.com/aws/jsii-runtime-go"

	awscdk "github.com/aws/aws-cdk-go/awscdk/v2"
	awsec2 "github.com/aws/aws-cdk-go/awscdk/v2/awsec2"
	awsecr "github.com/aws/aws-cdk-go/awscdk/v2/awsecr"
	awsecs "github.com/aws/aws-cdk-go/awscdk/v2/awsecs"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/shrimptails-f/codepipeline_practice/infra/application/config"
	"github.com/shrimptails-f/codepipeline_practice/infra/common"
)

type EcsStack struct {
	awscdk.Stack
	Cluster    awsecs.Cluster
	Service    awsecs.FargateService
	Repository awsecr.IRepository
}

func NewEcsStack(scope constructs.Construct, id string, cfg config.Config, albStack *AlbStack, props *awscdk.StackProps) *EcsStack {
	stack := awscdk.NewStack(scope, _jsii_.String(id), props)
	vpc := importNetworkVpc(stack, cfg)
	repository := importRepository(stack, cfg)

	cluster := awsecs.NewCluster(stack, _jsii_.String("Cluster"), &awsecs.ClusterProps{
		Vpc:         vpc,
		ClusterName: _jsii_.String(common.ResourceName(cfg.Environment, "cluster")),
	})

	serviceSecurityGroup := awsec2.NewSecurityGroup(stack, _jsii_.String("ServiceSecurityGroup"), &awsec2.SecurityGroupProps{
		Vpc:               vpc,
		AllowAllOutbound:  _jsii_.Bool(true),
		SecurityGroupName: _jsii_.String(common.ResourceName(cfg.Environment, "service-sg")),
	})
	serviceSecurityGroup.AddIngressRule(albStack.SecurityGroup, awsec2.Port_Tcp(_jsii_.Number(cfg.ContainerPort)), _jsii_.String("allow alb traffic"), _jsii_.Bool(false))

	taskDefinition := awsecs.NewFargateTaskDefinition(stack, _jsii_.String("TaskDefinition"), &awsecs.FargateTaskDefinitionProps{
		Cpu:            _jsii_.Number(cfg.TaskCPU),
		MemoryLimitMiB: _jsii_.Number(cfg.TaskMemoryMiB),
		Family:         _jsii_.String(common.ResourceName(cfg.Environment, "task")),
	})

	container := taskDefinition.AddContainer(_jsii_.String("AppContainer"), &awsecs.ContainerDefinitionOptions{
		ContainerName: _jsii_.String(common.AppContainerName),
		Image:         awsecs.ContainerImage_FromEcrRepository(repository, _jsii_.String(cfg.BootstrapImageTag)),
		Logging:       awsecs.LogDriver_AwsLogs(&awsecs.AwsLogDriverProps{StreamPrefix: _jsii_.String(common.ResourceName(cfg.Environment, "app"))}),
	})
	container.AddPortMappings(&awsecs.PortMapping{
		ContainerPort: _jsii_.Number(cfg.ContainerPort),
	})

	repository.GrantPull(taskDefinition.ExecutionRole())

	service := awsecs.NewFargateService(stack, _jsii_.String("Service"), &awsecs.FargateServiceProps{
		Cluster:        cluster,
		TaskDefinition: taskDefinition,
		DeploymentController: &awsecs.DeploymentController{
			Type: awsecs.DeploymentControllerType_CODE_DEPLOY,
		},
		DesiredCount:   _jsii_.Number(cfg.DesiredCount),
		AssignPublicIp: _jsii_.Bool(true),
		SecurityGroups: &[]awsec2.ISecurityGroup{serviceSecurityGroup},
		ServiceName:    _jsii_.String(common.ResourceName(cfg.Environment, "service")),
		VpcSubnets: &awsec2.SubnetSelection{
			SubnetType: awsec2.SubnetType_PUBLIC,
		},
	})

	albStack.TargetGroup.AddTarget(service.LoadBalancerTarget(&awsecs.LoadBalancerTargetOptions{
		ContainerName: _jsii_.String(common.AppContainerName),
		ContainerPort: _jsii_.Number(cfg.ContainerPort),
	}))

	return &EcsStack{
		Stack:      stack,
		Cluster:    cluster,
		Service:    service,
		Repository: repository,
	}
}

func importRepository(scope constructs.Construct, cfg config.Config) awsecr.IRepository {
	return awsecr.Repository_FromRepositoryName(
		scope,
		_jsii_.String(common.ResourceName(cfg.Environment, "repository")),
		awscdk.Fn_ImportValue(_jsii_.String(common.ExportName(cfg.Environment, "ecr-repository-name"))),
	)
}
