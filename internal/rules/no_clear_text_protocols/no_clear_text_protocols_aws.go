// SonarQube JavaScript Plugin
// Copyright (C) SonarSource Sàrl
// mailto:info AT sonarsource DOT com
//
// You can redistribute and/or modify this program under the terms of
// the Sonar Source-Available License Version 1, as published by SonarSource Sàrl.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
// See the Sonar Source-Available License for more details.
//
// You should have received a copy of the Sonar Source-Available License
// along with this program; if not, see https://sonarsource.com/license/ssal/
//
// Go translation of SonarJS rules/S5332/rule.aws.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5332/javascript
//
// DIVERGENCES:
//   - AwsCdkTemplate(map, { messages }) is aws.StaticTemplate: the map is an ordered slice
//     of aws.ConsumerEntry, the messages are rule.RuleMessage values passed to the
//     checkers, so there is no `meta.messages` (message ids: replicationGroup, noSSLTLS,
//     streamEncryptionDisabled, as in the TS).
//   - AwsCdkCheckArguments(messageId, needsProps, propertyName, values, silent, position)
//     is aws.CheckArguments(messages, needsProps, path, values, options...) with
//     WithSilent() and WithPosition(n); a `callExpression: AwsCdkCheckArguments(...)` is
//     checker.CallConsumer() and a function consumer is checker.Consumer() or
//     aws.NewConsumer(f), whose callbacks take the context first.
//   - In the TS, `AwsCdkCheckArguments('noSSLTLS', false, 'externalProtocol', {...}, false,
//     0)` passes `silent = false` and `position = 0`: here WithPosition(0).

package no_clear_text_protocols

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar/aws"
)

// Read-only after initialisation.
var sensitivePorts = []any{80, 8080, 8000, 8008}

var (
	replicationGroupMessage = rule.RuleMessage{
		Id:          "replicationGroup",
		Description: "Make sure that disabling transit encryption is safe here.",
	}
	noSSLTLSMessage = rule.RuleMessage{
		Id:          "noSSLTLS",
		Description: "Make sure that using network protocols without an SSL/TLS underlay is safe here.",
	}
	streamEncryptionDisabledMessage = rule.RuleMessage{
		Id:          "streamEncryptionDisabled",
		Description: "Make sure that disabling stream encryption is safe here.",
	}
)

func httpOrSensitivePort(position int) func(ctx rule.RuleContext, expr *ast.Node) {
	return func(ctx rule.RuleContext, expr *ast.Node) {
		httpProtocol := aws.CheckArguments(
			[]rule.RuleMessage{noSSLTLSMessage},
			false,
			[]string{"protocol"},
			&aws.ValuesByType{FQNs: &aws.FQNValues{Invalid: []string{"aws-cdk-lib.aws_elasticloadbalancingv2.ApplicationProtocol.HTTP"}}},
			aws.WithSilent(),
			aws.WithPosition(position),
		)
		node := httpProtocol(ctx, expr)
		if node != nil {
			ctx.ReportNode(node, noSSLTLSMessage)
		} else {
			missingProtocol := aws.CheckArguments(
				[]rule.RuleMessage{noSSLTLSMessage},
				true,
				[]string{"protocol"},
				nil,
				aws.WithSilent(),
				aws.WithPosition(position),
			)
			if missingProtocol(ctx, expr) != nil {
				portChecker := aws.CheckArguments(
					[]rule.RuleMessage{noSSLTLSMessage},
					false,
					[]string{"port"},
					&aws.ValuesByType{Primitives: &aws.PrimitiveValues{Invalid: sensitivePorts}},
					aws.WithSilent(),
					aws.WithPosition(position),
				)
				portNode := portChecker(ctx, expr)
				if portNode != nil {
					ctx.ReportNode(portNode, noSSLTLSMessage)
				}
			}
		}
	}
}

// networkListenerCheck is the shared body of the NetworkLoadBalancer.addListener and
// NetworkListener consumers: the TS repeats it with a different protocol list and
// argument position (position < 0 means the default position, the third argument).
func networkListenerCheck(invalidProtocols []string, position int) func(ctx rule.RuleContext, expr *ast.Node) {
	return func(ctx rule.RuleContext, expr *ast.Node) {
		options := []aws.CheckOption{aws.WithSilent()}
		if position >= 0 {
			options = append(options, aws.WithPosition(position))
		}
		httpProtocol := aws.CheckArguments(
			[]rule.RuleMessage{noSSLTLSMessage},
			false,
			[]string{"protocol"},
			&aws.ValuesByType{FQNs: &aws.FQNValues{Invalid: invalidProtocols}},
			options...,
		)
		node := httpProtocol(ctx, expr)
		if node != nil {
			ctx.ReportNode(node, noSSLTLSMessage)
		} else {
			missingProtocol := aws.CheckArguments([]rule.RuleMessage{noSSLTLSMessage}, true, []string{"protocol"}, nil, options...)
			if missingProtocol(ctx, expr) != nil {
				certificatesChecker := aws.CheckArguments([]rule.RuleMessage{noSSLTLSMessage}, true, []string{"certificates"}, nil, options...)
				portNode := certificatesChecker(ctx, expr)
				if portNode != nil {
					ctx.ReportNode(portNode, noSSLTLSMessage)
				}
			}
		}
	}
}

var loadBalancingProtocolsInvalid = []string{
	"aws-cdk-lib.aws_elasticloadbalancing.LoadBalancingProtocol.TCP",
	"aws-cdk-lib.aws_elasticloadbalancing.LoadBalancingProtocol.HTTP",
}

var noClearTextProtocolsAwsRule = aws.StaticTemplate("no-clear-text-protocols", []aws.ConsumerEntry{
	{
		FQN: "aws-cdk-lib.aws_elasticache.CfnReplicationGroup",
		Consumer: aws.NewConsumer(aws.CheckArguments(
			[]rule.RuleMessage{replicationGroupMessage},
			true,
			[]string{"transitEncryptionEnabled"},
			&aws.ValuesByType{Primitives: &aws.PrimitiveValues{Invalid: []any{false}}},
		).Consumer()),
	},
	{
		FQN: "aws-cdk-lib.aws_kinesis.Stream",
		Consumer: aws.NewConsumer(aws.CheckArguments(
			[]rule.RuleMessage{streamEncryptionDisabledMessage},
			false,
			[]string{"encryption"},
			&aws.ValuesByType{FQNs: &aws.FQNValues{Invalid: []string{"aws_cdk_lib.aws_kinesis.StreamEncryption.UNENCRYPTED"}}},
		).Consumer()),
	},
	{
		FQN: "aws-cdk-lib.aws_kinesis.CfnStream",
		Consumer: aws.NewConsumer(aws.CheckArguments(
			[]rule.RuleMessage{streamEncryptionDisabledMessage},
			true,
			[]string{"streamEncryption"},
			nil,
		).Consumer()),
	},
	{
		FQN: "aws-cdk-lib.aws_elasticloadbalancing.LoadBalancer",
		Consumer: aws.Consumer{
			CallExpression: aws.CheckArguments(
				[]rule.RuleMessage{noSSLTLSMessage},
				false,
				[]string{"externalProtocol"},
				&aws.ValuesByType{FQNs: &aws.FQNValues{Invalid: loadBalancingProtocolsInvalid}},
				aws.WithPosition(0),
			).CallConsumer(),
			FunctionName: "addListener",
			NewExpression: aws.CheckArguments(
				[]rule.RuleMessage{noSSLTLSMessage},
				false,
				[]string{"listeners", "externalProtocol"},
				&aws.ValuesByType{FQNs: &aws.FQNValues{Invalid: loadBalancingProtocolsInvalid}},
			).Consumer(),
		},
	},
	{
		FQN: "aws-cdk-lib.aws_elasticloadbalancing.CfnLoadBalancer",
		Consumer: aws.NewConsumer(aws.CheckArguments(
			[]rule.RuleMessage{noSSLTLSMessage},
			false,
			[]string{"listeners", "protocol"},
			&aws.ValuesByType{Primitives: &aws.PrimitiveValues{Invalid: []any{"tcp", "http"}, CaseInsensitive: true}},
		).Consumer()),
	},
	{
		FQN: "aws-cdk-lib.aws_elasticloadbalancingv2.ApplicationLoadBalancer",
		Consumer: aws.Consumer{
			CallExpression: func(ctx rule.RuleContext, expr *ast.Node, _ string) { httpOrSensitivePort(1)(ctx, expr) },
			FunctionName:   "addListener",
		},
	},
	{
		FQN:      "aws-cdk-lib.aws_elasticloadbalancingv2.ApplicationListener",
		Consumer: aws.NewConsumer(httpOrSensitivePort(2)),
	},
	{
		FQN: "aws-cdk-lib.aws_elasticloadbalancingv2.NetworkLoadBalancer",
		Consumer: aws.Consumer{
			CallExpression: func(ctx rule.RuleContext, expr *ast.Node, _ string) {
				networkListenerCheck([]string{
					"aws-cdk-lib.aws_elasticloadbalancingv2.Protocol.HTTP",
					"aws-cdk-lib.aws_elasticloadbalancingv2.Protocol.TCP",
					"aws-cdk-lib.aws_elasticloadbalancingv2.Protocol.UDP",
					"aws-cdk-lib.aws_elasticloadbalancingv2.Protocol.TCP_UDP",
				}, 1)(ctx, expr)
			},
			FunctionName: "addListener",
		},
	},
	{
		FQN: "aws-cdk-lib.aws_elasticloadbalancingv2.NetworkListener",
		Consumer: aws.NewConsumer(networkListenerCheck([]string{
			"aws-cdk-lib.aws_elasticloadbalancingv2.Protocol.TCP",
			"aws-cdk-lib.aws_elasticloadbalancingv2.Protocol.UDP",
			"aws-cdk-lib.aws_elasticloadbalancingv2.Protocol.TCP_UDP",
		}, -1)),
	},
	{
		FQN: "aws-cdk-lib.aws_elasticloadbalancingv2.CfnListener",
		Consumer: aws.NewConsumer(aws.CheckArguments(
			[]rule.RuleMessage{noSSLTLSMessage},
			false,
			[]string{"protocol"},
			&aws.ValuesByType{Primitives: &aws.PrimitiveValues{Invalid: []any{"HTTP", "TCP", "UDP", "TCP_UDP"}, CaseInsensitive: true}},
		).Consumer()),
	},
})
