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
// Go translation of SonarJS rules/S4423/rule.aws.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S4423/javascript
//
// DIVERGENCES:
//   - AwsCdkTemplate(map, meta) is aws.StaticTemplate with an ordered entry slice; the
//     `meta.messages` are the rule.RuleMessage values passed to CheckArguments.
//   - A two-id message list ['AWSOpenElasticSearch', 'enforceTLS12'] is the two-message
//     slice {omitted, invalid} of aws.CheckArguments.

package weak_ssl

import (
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar/aws"
)

var (
	enforceTLS12Message = rule.RuleMessage{
		Id:          "enforceTLS12",
		Description: "Change this code to enforce TLS 1.2 or above.",
	}
	awsApiGatewayMessage = rule.RuleMessage{
		Id:          "AWSApiGateway",
		Description: "Change this code to enforce TLS 1.2 or above.",
	}
	awsOpenElasticSearchMessage = rule.RuleMessage{
		Id:          "AWSOpenElasticSearch",
		Description: `Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.`,
	}
)

var weakSslAwsRule = aws.StaticTemplate("weak-ssl", []aws.ConsumerEntry{
	{
		FQN: "aws_cdk_lib.aws_apigateway.CfnDomainName",
		Consumer: aws.Consumer{NewExpression: aws.CheckArguments(
			[]rule.RuleMessage{awsApiGatewayMessage},
			true,
			[]string{"securityPolicy"},
			&aws.ValuesByType{Primitives: &aws.PrimitiveValues{Valid: []any{"TLS_1_2"}}},
		).Consumer()},
	},
	{
		FQN: "aws_cdk_lib.aws_apigateway.DomainName",
		Consumer: aws.Consumer{NewExpression: aws.CheckArguments(
			[]rule.RuleMessage{awsApiGatewayMessage},
			false,
			[]string{"securityPolicy"},
			&aws.ValuesByType{FQNs: &aws.FQNValues{Valid: []string{"aws_cdk_lib.aws_apigateway.SecurityPolicy.TLS_1_2"}}},
		).Consumer()},
	},
	{
		FQN: "aws_cdk_lib.aws_elasticsearch.CfnDomain",
		Consumer: aws.Consumer{NewExpression: aws.CheckArguments(
			[]rule.RuleMessage{awsOpenElasticSearchMessage, enforceTLS12Message},
			true,
			[]string{"domainEndpointOptions", "tlsSecurityPolicy"},
			&aws.ValuesByType{Primitives: &aws.PrimitiveValues{Valid: []any{"Policy-Min-TLS-1-2-2019-07", "Policy-Min-TLS-1-2-PFS-2023-10"}}},
		).Consumer()},
	},
	{
		FQN: "aws_cdk_lib.aws_opensearchservice.Domain",
		Consumer: aws.Consumer{NewExpression: aws.CheckArguments(
			[]rule.RuleMessage{awsOpenElasticSearchMessage, enforceTLS12Message},
			true,
			[]string{"tlsSecurityPolicy"},
			&aws.ValuesByType{FQNs: &aws.FQNValues{Valid: []string{
				"aws_cdk_lib.aws_opensearchservice.TLSSecurityPolicy.TLS_1_2",
				"aws_cdk_lib.aws_opensearchservice.TLSSecurityPolicy.TLS_1_2_PFS",
			}}},
		).Consumer()},
	},
	{
		FQN: "aws_cdk_lib.aws_opensearchservice.CfnDomain",
		Consumer: aws.Consumer{NewExpression: aws.CheckArguments(
			[]rule.RuleMessage{awsOpenElasticSearchMessage, enforceTLS12Message},
			true,
			[]string{"domainEndpointOptions", "tlsSecurityPolicy"},
			&aws.ValuesByType{Primitives: &aws.PrimitiveValues{Valid: []any{"Policy-Min-TLS-1-2-2019-07", "Policy-Min-TLS-1-2-PFS-2023-10"}}},
		).Consumer()},
	},
	{
		FQN: "aws_cdk_lib.aws_elasticsearch.Domain",
		Consumer: aws.Consumer{NewExpression: aws.CheckArguments(
			[]rule.RuleMessage{awsOpenElasticSearchMessage, enforceTLS12Message},
			true,
			[]string{"tlsSecurityPolicy"},
			&aws.ValuesByType{FQNs: &aws.FQNValues{Valid: []string{
				"aws_cdk_lib.aws_elasticsearch.TLSSecurityPolicy.TLS_1_2",
				"aws_cdk_lib.aws_elasticsearch.TLSSecurityPolicy.TLS_1_2_PFS",
			}}},
		).Consumer()},
	},
})
