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
// Go translation of SonarJS rules/S2077/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S2077/javascript
//
// DIVERGENCES:
//   - tsgolint always provides type information, so `hasTypeInformation` is
//     always true and the FQN always comes from getFullyQualifiedNameTS. The
//     ESTree branch (getFullyQualifiedName on the callee) is kept but is
//     unreachable. The SonarJS unit tests for this rule run WITHOUT type
//     information (DefaultParserRuleTester), i.e. through the ESTree branch. The
//     TS branch returns null for a receiver created with `new` (`new
//     pg.Client()`, `new sqlite3.Database()`, ...), so those test cases do not
//     report here (rules/helpers/module-ts.ts has no NewExpression case either);
//     they are kept in the Go test as skipped cases. This is the
//     behaviour the TS rule has whenever type information is available.
//   - In ESTree, the argument `x?.concat()` is a ChainExpression, not a
//     CallExpression, and the callee of `(x?.concat)(y)` is a ChainExpression, not
//     a MemberExpression, so isQuestionable returns false for both. The Go code
//     mirrors this with HasChainExpressionParent.
//   - `import(x)` is an ESTree ImportExpression, not a CallExpression; the
//     listener and isQuestionable skip TS CallExpressions whose callee is the
//     `import` keyword.

package sql_queries

import (
	"slices"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// sqlQuerySignatures is a set (membership only); the TS Set is never iterated.
var sqlQuerySignatures = []string{
	"pg.Client.query",
	"pg.Pool.query",
	"mysql.createConnection.query",
	"mysql.createPool.query",
	"mysql.createPoolCluster.query",
	"mysql2.createConnection.query",
	"mysql2.createPool.query",
	"mysql2.createPoolCluster.query",
	"sequelize.Sequelize.query", // Sequelize is typically destructured: const { Sequelize } = require('sequelize')
	"sqlite3.Database.run",
	"sqlite3.Database.get",
	"sqlite3.Database.all",
	"sqlite3.Database.each",
	"sqlite3.Database.exec",
	"better-sqlite3.exec",
	"better-sqlite3.prepare",
	"mssql.ConnectionPool.query",
	"mssql.Request.query",
	"mssql.Request.batch",
	"mssql.Request.execute",
	"mysql2.createConnection.execute",
	"oracledb.getConnection.execute",
	"oracledb.getConnection.executeMany",
	"oracledb.getConnection.queryStream",
	"pg-promise.any",
	"pg-promise.each",
	"pg-promise.func",
	"pg-promise.many",
	"pg-promise.manyOrNone",
	"pg-promise.map",
	"pg-promise.multi",
	"pg-promise.multiResult",
	"pg-promise.none",
	"pg-promise.one",
	"pg-promise.oneOrNone",
	"pg-promise.proc",
	"pg-promise.query",
	"pg-promise.result",
	"knex.raw",
	"knex.whereRaw",
	"knex.havingRaw",
	"knex.groupByRaw",
	"knex.orderByRaw",
	"knex.joinRaw",
	"typeorm.createConnection.query",
	"typeorm.getConnection.query",
	"typeorm.getManager.query",
	"typeorm.getRepository.query",
}

func buildSafeQueryMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "safeQuery",
		Description: "Make sure that executing SQL queries is safe here.",
	}
}

var SqlQueriesRule = rule.Rule{
	Name: "sql-queries",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		hasTypeInformation := sonar.IsRequiredParserServices(ctx)
		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				if isImportExpression(node) {
					// ESTree ImportExpression, not a CallExpression
					return
				}
				var fqn string
				var ok bool
				if hasTypeInformation {
					fqn, ok = sonar.GetFullyQualifiedNameTS(ctx, node)
				} else {
					fqn, ok = sonar.GetFullyQualifiedName(ctx, sonar.Callee(node))
				}
				var firstArgument *ast.Node
				if arguments := node.Arguments(); len(arguments) > 0 {
					firstArgument = sonar.Unparen(arguments[0])
				}
				if ok && fqn != "" && slices.Contains(sqlQuerySignatures, fqn) && isQuestionable(firstArgument) {
					ctx.ReportNode(sonar.Callee(node), buildSafeQueryMessage())
				}
			},
		}
	},
}

func isImportExpression(node *ast.Node) bool {
	return node.Kind == ast.KindCallExpression && node.Expression().Kind == ast.KindImportKeyword
}

// isESTreeCallExpression is ESTree `node.type === 'CallExpression'`: not an
// ImportExpression and not wrapped in a ChainExpression.
func isESTreeCallExpression(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindCallExpression && !isImportExpression(node) &&
		!sonar.HasChainExpressionParent(node)
}

func isQuestionable(sqlQuery *ast.Node) bool {
	if sqlQuery == nil {
		return false
	}
	if isTemplateWithVar(sqlQuery) {
		return true
	}
	if isConcatenation(sqlQuery) {
		return isVariableConcat(sqlQuery)
	}
	if !isESTreeCallExpression(sqlQuery) {
		return false
	}
	// ESTree: a callee such as `(x?.concat)` is a ChainExpression, not a MemberExpression.
	callee := sonar.Callee(sqlQuery)
	return !sonar.HasChainExpressionParent(callee) && sonar.IsMemberWithProperty(callee, "concat", "replace")
}

func isVariableConcat(node *ast.Node) bool {
	binary := node.AsBinaryExpression()
	left := sonar.Unparen(binary.Left)
	right := sonar.Unparen(binary.Right)
	if !isHardcodedLiteral(right) {
		return true
	}
	if isConcatenation(left) {
		return isVariableConcat(left)
	}
	return !isHardcodedLiteral(left)
}

func isTemplateWithVar(node *ast.Node) bool {
	// A TemplateExpression always has at least one span (`expressions.length !== 0`).
	return node.Kind == ast.KindTemplateExpression
}

func isTemplateWithoutVar(node *ast.Node) bool {
	return node.Kind == ast.KindNoSubstitutionTemplateLiteral
}

func isConcatenation(node *ast.Node) bool {
	return sonar.IsBinaryPlus(node)
}

func isHardcodedLiteral(node *ast.Node) bool {
	return sonar.IsLiteral(node) || isTemplateWithoutVar(node)
}
