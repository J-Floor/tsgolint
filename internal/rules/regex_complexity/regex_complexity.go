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
// Go translation of SonarJS rules/S5843/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5843/javascript
//
// DIVERGENCES:
//   - Options: the TS rule reads `context.options[0]?.threshold ?? 20` (an array
//     with one object, schema maxItems 1). Go decodes the options object with
//     utils.UnmarshalOptions into RegexComplexityOptions (config.ts `threshold`,
//     default 20); a missing or null threshold gives 20, an explicit 0 stays 0.
//   - Message: the TS message is raw (no messageId); the Go rule-local id is
//     "message". `report(..., secondaryLocations, cost)` is sonar.Report: the
//     `cost` argument and the sonar-runtime JSON encoding do not exist (CONTRACT
//     section 5); the secondary locations are always emitted as labeled ranges.
//   - Secondary locations are UTF-8 byte ranges computed by regex.GetRegexpLocation
//     from UTF-16 regexpp offsets; a null location (empty range) is skipped, as in
//     TS (`if (loc)`).
//   - The `Literal[regex]:exit`, `NewExpression:exit` and `CallExpression:exit`
//     selectors are the exit listeners of KindRegularExpressionLiteral (checked
//     with sonar.IsRegexLiteral, which also covers the TS `regex` property),
//     KindNewExpression and KindCallExpression (an `import(...)` call is an ESTree
//     ImportExpression and is skipped). `Program:exit` is the exit listener of
//     KindEndOfFile.
//   - `isRequiredParserServices(services)` is sonar.IsRequiredParserServices(ctx),
//     always true under tsgolint.
//   - ESTree has no parentheses: the argument of a string regex method call, the
//     RegExp argument, the operands of `+` and an identifier's initializer are
//     unparenthesised before they are inspected.
//   - `handledIdentifiers` compares nodes by identity (*ast.Node pointers).
//   - Disjunction is the regex.Alternation interface (Pattern, Group,
//     CapturingGroup, lookaround Assertion).

package regex_complexity

import (
	"fmt"
	"slices"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const defaultThreshold = 20

func buildMessage(complexity int, threshold int) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "message",
		Description: fmt.Sprintf("Simplify this regular expression to reduce its complexity from %d to the %d allowed.", complexity, threshold),
	}
}

var RegexComplexityRule = rule.Rule{
	Name: "regex-complexity",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[RegexComplexityOptions](options, "regex-complexity")
		threshold := defaultThreshold
		if opts.Threshold != nil {
			threshold = *opts.Threshold
		}
		var regexNodes []*ast.Node
		return rule.RuleListeners{
			rule.ListenerOnExit(ast.KindRegularExpressionLiteral): func(node *ast.Node) {
				if sonar.IsRegexLiteral(node) {
					regexNodes = append(regexNodes, node)
				}
			},
			rule.ListenerOnExit(ast.KindNewExpression): func(node *ast.Node) {
				if regex.IsRegExpConstructor(node) {
					regexNodes = append(regexNodes, node)
				}
			},
			rule.ListenerOnExit(ast.KindCallExpression): func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					return
				}
				callExpr := node
				if sonar.IsRequiredParserServices(ctx) && regex.IsStringRegexMethodCall(callExpr, ctx) {
					regexNodes = append(regexNodes, sonar.Unparen(callExpr.Arguments()[0]))
				} else if regex.IsRegExpConstructor(callExpr) {
					regexNodes = append(regexNodes, callExpr)
				}
			},
			rule.ListenerOnExit(ast.KindEndOfFile): func(node *ast.Node) {
				for _, regexNode := range regexNodes {
					checkRegexComplexity(regexNode, threshold, ctx)
				}
			},
		}
	},
}

func checkRegexComplexity(regexNode *ast.Node, threshold int, ctx rule.RuleContext) {
	for _, regexParts := range findRegexParts(regexNode, ctx) {
		complexity := 0
		var secondaryLocations []sonar.IssueLocation
		for _, regexPart := range regexParts {
			calculator := newComplexityCalculator(regexPart, ctx)
			calculator.visit()
			for _, component := range calculator.components {
				secondaryLocations = append(secondaryLocations, sonar.ToSecondaryLocationRange(component.location, component.message))
			}
			complexity += calculator.complexity
		}
		if complexity > threshold {
			sonar.Report(
				ctx,
				sonar.ReportDescriptor{
					Message: buildMessage(complexity, threshold),
					Node:    regexParts[0],
				},
				secondaryLocations,
			)
		}
	}
}

// RegexPart is a regex literal, a string literal or a static template literal.
func findRegexParts(node *ast.Node, ctx rule.RuleContext) [][]*ast.Node {
	finder := &regexPartFinder{ctx: ctx}
	finder.find(node)
	return finder.parts
}

type regexPartFinder struct {
	ctx                rule.RuleContext
	parts              [][]*ast.Node
	handledIdentifiers []*ast.Node
}

func (f *regexPartFinder) find(node *ast.Node) {
	node = sonar.Unparen(node)
	if node == nil {
		return
	}
	if regex.IsRegExpConstructor(node) {
		f.find(node.Arguments()[0])
	} else if sonar.IsRegexLiteral(node) {
		f.parts = append(f.parts, []*ast.Node{node})
	} else if sonar.IsStringLiteral(node) {
		f.parts = append(f.parts, []*ast.Node{node})
	} else if sonar.IsStaticTemplateLiteral(node) {
		f.parts = append(f.parts, []*ast.Node{node})
	} else if sonar.IsIdentifier(node) {
		if !slices.Contains(f.handledIdentifiers, node) {
			f.handledIdentifiers = append(f.handledIdentifiers, node)

			initializer := sonar.GetUniqueWriteUsage(f.ctx, node.Text(), node)

			if initializer != nil {
				f.find(initializer)
			}
		}
	} else if sonar.IsBinaryPlus(node) {
		var literals []*ast.Node
		binary := node.AsBinaryExpression()
		f.findInStringConcatenation(binary.Left, &literals)
		f.findInStringConcatenation(binary.Right, &literals)
		if len(literals) > 0 {
			f.parts = append(f.parts, literals)
		}
	}
}

func (f *regexPartFinder) findInStringConcatenation(node *ast.Node, literals *[]*ast.Node) {
	node = sonar.Unparen(node)
	if sonar.IsStringLiteral(node) {
		*literals = append(*literals, node)
	} else if sonar.IsBinaryPlus(node) {
		binary := node.AsBinaryExpression()
		f.findInStringConcatenation(binary.Left, literals)
		f.findInStringConcatenation(binary.Right, literals)
	} else {
		f.find(node)
	}
}

type complexityComponent struct {
	location core.TextRange
	message  string
}

type complexityCalculator struct {
	nesting      int
	complexity   int
	components   []complexityComponent
	regexPartAST *regex.RegExpLiteral
	regexPart    *ast.Node
	ctx          rule.RuleContext
}

func newComplexityCalculator(regexPart *ast.Node, ctx rule.RuleContext) *complexityCalculator {
	return &complexityCalculator{
		nesting:      1,
		regexPart:    regexPart,
		ctx:          ctx,
		regexPartAST: regex.GetParsedRegex(regexPart, ctx),
	}
}

func (c *complexityCalculator) visit() {
	if c.regexPartAST == nil {
		return
	}
	regex.VisitRegExpAST(c.regexPartAST, regex.RegExpVisitorHandlers{
		OnAssertionEnter: func(node *regex.Assertion) {
			/* lookaround */
			if node.Kind == "lookahead" || node.Kind == "lookbehind" {
				r := regex.GetRegexpRange(c.regexPart, node)
				start, end := r[0], r[1]
				prefix := len("?<=")
				if node.Kind == "lookahead" {
					prefix = len("?=")
				}
				c.increaseComplexity(c.nesting, node, [2]int{0, -(end - start - 1) + prefix})
				c.nesting++
				c.onDisjunctionEnter(node)
			}
		},
		OnAssertionLeave: func(node *regex.Assertion) {
			/* lookaround */
			if node.Kind == "lookahead" || node.Kind == "lookbehind" {
				c.onDisjunctionLeave(node)
				c.nesting--
			}
		},
		OnBackreferenceEnter: func(node *regex.Backreference) {
			c.increaseComplexity(1, node, [2]int{})
		},
		OnCapturingGroupEnter: func(node *regex.CapturingGroup) {
			/* disjunction */
			c.onDisjunctionEnter(node)
		},
		OnCapturingGroupLeave: func(node *regex.CapturingGroup) {
			/* disjunction */
			c.onDisjunctionLeave(node)
		},
		OnCharacterClassEnter: func(node *regex.CharacterClass) {
			/* character class */
			r := regex.GetRegexpRange(c.regexPart, node)
			start, end := r[0], r[1]
			c.increaseComplexity(1, node, [2]int{0, -(end - start - 1)})
			c.nesting++
		},
		OnCharacterClassLeave: func(_ *regex.CharacterClass) {
			/* character class */
			c.nesting--
		},
		OnGroupEnter: func(node *regex.Group) {
			/* disjunction */
			c.onDisjunctionEnter(node)
		},
		OnGroupLeave: func(node *regex.Group) {
			/* disjunction */
			c.onDisjunctionLeave(node)
		},
		OnPatternEnter: func(node *regex.Pattern) {
			/* disjunction */
			c.onDisjunctionEnter(node)
		},
		OnPatternLeave: func(node *regex.Pattern) {
			/* disjunction */
			c.onDisjunctionLeave(node)
		},
		OnQuantifierEnter: func(node *regex.Quantifier) {
			/* repetition */
			startRange := regex.GetRegexpRange(c.regexPart, node)
			elementRange := regex.GetRegexpRange(c.regexPart, node.Element)
			start, end := startRange[0], elementRange[1]
			c.increaseComplexity(c.nesting, node, [2]int{end - start, 0})
			c.nesting++
		},
		OnQuantifierLeave: func(_ *regex.Quantifier) {
			/* repetition */
			c.nesting--
		},
	})
}

func (c *complexityCalculator) increaseComplexity(increment int, node regex.Node, offset [2]int) {
	c.complexity += increment
	message := fmt.Sprintf("+%d", increment)
	if increment > 1 {
		message += fmt.Sprintf(" (incl %d for nesting)", increment-1)
	}
	loc := regex.GetRegexpLocation(c.regexPart, node, c.ctx, offset)
	if loc != nil {
		c.components = append(c.components, complexityComponent{location: *loc, message: message})
	}
}

func (c *complexityCalculator) onDisjunctionEnter(node regex.Alternation) {
	if len(node.GetAlternatives()) > 1 {
		alternatives := node.GetAlternatives()
		increment := c.nesting
		for len(alternatives) > 1 {
			r := regex.GetRegexpRange(c.regexPart, alternatives[1])
			start, end := r[0], r[1]
			c.increaseComplexity(increment, alternatives[1], [2]int{-1, -(end - start)})
			increment = 1
			alternatives = alternatives[1:]
		}
		c.nesting++
	}
}

func (c *complexityCalculator) onDisjunctionLeave(node regex.Alternation) {
	if len(node.GetAlternatives()) > 1 {
		c.nesting--
	}
}
