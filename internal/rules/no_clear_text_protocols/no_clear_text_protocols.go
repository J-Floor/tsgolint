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
// Go translation of SonarJS rules/S5332/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5332/javascript
//
// The rule merges the network-protocols rule (no_clear_text_protocols_lib.go, rule.lib.ts)
// and the AWS CDK rule (no_clear_text_protocols_aws.go, rule.aws.ts); the exclusions
// of the Commons package are in cleartext_protocol_exclusions.go.
//
// DIVERGENCES:
//   - `generateMeta` and the hand-merged `meta.messages` do not exist in Go: the message ids
//     are insecureProtocol (lib) and replicationGroup, noSSLTLS, streamEncryptionDisabled
//     (aws), as in the TS.
//   - `mergeRules(a.create(ctx), b.create(ctx))` is aws.MergeRules, which merges the
//     listeners per node kind (both rules register ast.KindCallExpression; the lib rule
//     runs first, as in the TS).

package no_clear_text_protocols

import (
	"github.com/typescript-eslint/tsgolint/internal/sonar/aws"
)

var NoClearTextProtocolsRule = aws.MergeRules("no-clear-text-protocols", noClearTextProtocolsLibRule, noClearTextProtocolsAwsRule)
