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
// Go translation of SonarJS rules/S4423/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S4423/javascript
//
// DIVERGENCES:
//   - mergeRules(librariesRule.create(context), awsRule.create(context)) is
//     aws.MergeRules; the hand-merged `meta.messages` do not exist in Go (each report
//     carries its rule.RuleMessage).

package weak_ssl

import (
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar/aws"
)

var WeakSslRule rule.Rule = aws.MergeRules("weak-ssl", weakSslLibRule, weakSslAwsRule)
