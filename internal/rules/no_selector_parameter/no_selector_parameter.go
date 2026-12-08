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
// Go translation of SonarJS rules/S2301/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S2301/javascript
//
// DIVERGENCES:
//   - ESTree `FunctionExpression` also stands for the value of a method,
//     accessor or constructor (CONTRACT.md); those TS nodes are handled by the
//     FunctionExpression listener. Their ESTree parent is a MethodDefinition (class)
//     or a Property (object literal); isCallbackArgument models that Property from
//     the TS method node itself (its key is the method name).
//   - `Identifier` listener: TS Identifier nodes that ESTree represents as
//     JSXIdentifier (JSX tag and attribute names) are skipped. The identifiers of
//     a member tag name (`<A.B>`) are not skipped (ESTree: JSXMemberExpression of
//     JSXIdentifiers); this only matters inside a suspect test expression.
//   - The secondary location covers the parameter's type annotation, because the
//     typescript-estree Identifier of a typed parameter (`ofAge: boolean`) spans it.
//     A rest parameter's annotation belongs to the RestElement in ESTree, so it is
//     not included.
//   - hasSideEffects: ESTree has no ParenthesizedExpression (it is skipped), and an
//     optional chain (`a?.b()`) is an ESTree ChainExpression, which falls into the
//     `default` branch. `import(x)` is an ESTree ImportExpression (default branch).
//     TS wrappers (`as`, `!`, `satisfies`, `<T>x`) also fall into `default`, as in
//     the TS rule.
//   - String(key.value) of a numeric or bigint literal key is never matched against
//     /^on[A-Z]/ by evaluating the number: such a string starts with a digit, `-`
//     or `I`/`N` (Infinity, NaN), never with "on", so the Go code treats it as a
//     non-match directly.
//   - The SonarJS JavaScript case runs without type information (the TS rule
//     returns {}); here it runs with types. Its parameters are untyped (`any`), so it
//     stays valid.

package no_selector_parameter

import (
	"slices"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const message = `Provide multiple methods instead of using "{{parameterName}}" to determine which action to take.`

func buildMessage(parameterName string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "message",
		Description: sonar.ExpandMessage(message, sonar.MessageData{Key: "parameterName", Value: parameterName}),
	}
}

// A suspect test node is a test node that is the only child of a function body
var NoSelectorParameterRule = rule.Rule{
	Name: "no-selector-parameter",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		if !sonar.IsRequiredParserServices(ctx) {
			return rule.RuleListeners{}
		}

		var suspectTestNodes []*ast.Node
		var suspectBodies []*ast.Node
		var suspectReturnStatements []*ast.Node

		handleFunctionBody := func(node *ast.Node) {
			statements := node.Statements()

			if len(statements) == 1 {
				suspectBodies = append(suspectBodies, statements[0])
			}
		}

		var isAChildOf func(identifier *ast.Node, node *ast.Node) bool
		isAChildOf = func(identifier *ast.Node, node *ast.Node) bool {
			if sonar.HasParent(identifier) {
				if identifier.Parent == node {
					return true
				}
				return isAChildOf(identifier.Parent, node)
			}
			return false
		}

		// FunctionExpression (and the FunctionExpression value of methods, accessors
		// and constructors)
		functionExpression := func(node *ast.Node) {
			if !sonar.IsFunctionNode(node) {
				return
			}
			if isCallbackArgument(node) {
				// Omit this function expression as it's provided as an anonymous lambda
				return
			}
			handleFunctionBody(node.Body())
		}

		return rule.RuleListeners{
			ast.KindFunctionDeclaration: func(node *ast.Node) {
				if node.Body() == nil {
					// TSDeclareFunction
					return
				}
				handleFunctionBody(node.Body())
			},
			ast.KindFunctionExpression: functionExpression,
			ast.KindMethodDeclaration:  functionExpression,
			ast.KindGetAccessor:        functionExpression,
			ast.KindSetAccessor:        functionExpression,
			ast.KindConstructor:        functionExpression,
			ast.KindArrowFunction: func(node *ast.Node) {
				if isCallbackArgument(node) {
					// Omit this arrow function expression as it's provided as an anonymous lambda
					return
				}
				if node.Body().Kind == ast.KindBlock {
					handleFunctionBody(node.Body())
				}
			},
			ast.KindIdentifier: func(node *ast.Node) {
				if ast.IsJsxTagName(node) || isJsxAttributeName(node) {
					// JSXIdentifier in ESTree
					return
				}
				// An identifier is suspect if it is a direct or indirect child of a suspect node,
				// or if it is a suspect node itself
				isSuspect := slices.ContainsFunc(suspectTestNodes, func(testNode *ast.Node) bool {
					return testNode == node || isAChildOf(node, testNode)
				})

				if !isSuspect {
					return
				}

				variable := sonar.GetVariableFromIdentifier(node, sonar.GetScope(ctx, node))

				if variable != nil && len(variable.Defs) > 0 {
					definition := variable.Defs[len(variable.Defs)-1]

					if definition.Type == sonar.DefinitionTypeParameter {
						t := sonar.GetTypeFromTreeNode(ctx, definition.Name)

						if sonar.IsBooleanType(t) && !isESTreePropertyValue(definition.Name) {
							sonar.Report(
								ctx,
								sonar.ReportDescriptor{
									Node:    node,
									Message: buildMessage(variable.Name),
								},
								[]sonar.IssueLocation{
									sonar.ToSecondaryLocationRange(
										parameterIdentifierRange(ctx.SourceFile, definition.Name),
										`Parameter "`+variable.Name+`" was declared here`,
									),
								},
							)
						}
					}
				}
			},
			ast.KindConditionalExpression: func(node *ast.Node) {
				// A conditional expression is suspect if it is the direct child of a suspect body or the direct child of a suspect return statement,
				// AND both branches have side effects (function calls, new expressions, etc.)
				// Simple value transformations like `value ? 'Yes' : 'No'` should not be flagged.
				parent := sonar.ESTreeParent(node)

				if slices.Contains(suspectBodies, parent) || slices.Contains(suspectReturnStatements, parent) {
					conditional := node.AsConditionalExpression()
					// Don't flag if both branches are pure expressions (no side effects)
					if !hasSideEffects(conditional.WhenTrue) && !hasSideEffects(conditional.WhenFalse) {
						return
					}
					suspectTestNodes = append(suspectTestNodes, sonar.Unparen(conditional.Condition))
				}
			},
			ast.KindIfStatement: func(node *ast.Node) {
				if slices.Contains(suspectBodies, node) && node.AsIfStatement().ElseStatement != nil {
					suspectTestNodes = append(suspectTestNodes, sonar.Unparen(node.AsIfStatement().Expression))
				}
			},
			rule.ListenerOnExit(ast.KindIfStatement): func(node *ast.Node) {
				if slices.Contains(suspectBodies, node) && node.AsIfStatement().ElseStatement != nil {
					suspectTestNodes = suspectTestNodes[:len(suspectTestNodes)-1]
				}
			},
			ast.KindReturnStatement: func(node *ast.Node) {
				if slices.Contains(suspectBodies, node) {
					suspectReturnStatements = append(suspectReturnStatements, node)
				}
			},
			rule.ListenerOnExit(ast.KindReturnStatement): func(node *ast.Node) {
				if slices.Contains(suspectBodies, node) {
					suspectReturnStatements = suspectReturnStatements[:len(suspectReturnStatements)-1]
				}
			},
		}
	},
}

func isJsxAttributeName(node *ast.Node) bool {
	return node.Parent != nil && node.Parent.Kind == ast.KindJsxAttribute && node.Parent.Name() == node
}

// isESTreePropertyValue is `definitionParent?.type === 'Property'` for the
// Identifier of a parameter definition: in ESTree the identifier's parent is a
// Property when it is the (non-defaulted) value of an object-pattern element
// (`{ a }`, `{ a: b }`).
func isESTreePropertyValue(name *ast.Node) bool {
	element := name.Parent
	if element == nil || element.Kind != ast.KindBindingElement || element.Name() != name {
		return false
	}
	if element.Parent == nil || element.Parent.Kind != ast.KindObjectBindingPattern {
		return false
	}
	binding := element.AsBindingElement()
	// `{ a = 1 }` -> AssignmentPattern, `{ ...a }` -> RestElement
	return binding.Initializer == nil && binding.DotDotDotToken == nil
}

// parameterIdentifierRange is the typescript-estree range of a parameter's
// Identifier, which includes its `?` and type annotation (`ofAge?: boolean`).
func parameterIdentifierRange(file *ast.SourceFile, name *ast.Node) core.TextRange {
	r := utils.TrimNodeTextRange(file, name)
	param := name.Parent
	if param != nil && param.Kind == ast.KindParameter && param.Name() == name {
		p := param.AsParameterDeclaration()
		if p.DotDotDotToken == nil {
			if typeNode := sonar.ESTreeTypeAnnotation(p.Type); typeNode != nil {
				return r.WithEnd(typeNode.End())
			}
			if p.QuestionToken != nil {
				return r.WithEnd(p.QuestionToken.End())
			}
		}
	}
	return r
}

// isCallbackArgument is the Go form of `isCallbackArgument(node)`.
func isCallbackArgument(node *ast.Node) bool {
	// ESTree parent of the FunctionExpression of a method / accessor in an object
	// literal is a Property whose key is the method name; in a class it is a
	// MethodDefinition.
	var propertyKey *ast.Node
	isProperty := false
	var parent *ast.Node
	switch node.Kind {
	case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor:
		if node.Parent != nil && node.Parent.Kind == ast.KindObjectLiteralExpression {
			isProperty = true
			propertyKey = node.Name()
		}
	default:
		parent = sonar.ESTreeParent(node)
		if parent != nil && parent.Kind == ast.KindPropertyAssignment && sonar.Unparen(parent.Initializer()) == node {
			isProperty = true
			propertyKey = parent.Name()
		}
	}

	// Check if the function is assigned to an event handler property (e.g. onChange, onFinish)
	isEventHandlerProperty := isProperty &&
		propertyKey.Kind != ast.KindComputedPropertyName &&
		(propertyKey.Kind == ast.KindIdentifier || isLiteralKey(propertyKey)) &&
		matchesOnUppercase(propertyKeyString(propertyKey))

	isCallArgument := false
	if parent != nil && parent.Kind == ast.KindCallExpression && parent.Expression().Kind != ast.KindImportKeyword {
		isCallArgument = slices.ContainsFunc(parent.Arguments(), func(argument *ast.Node) bool {
			return sonar.Unparen(argument) == node
		})
	}

	return isCallArgument ||
		(parent != nil && parent.Kind == ast.KindJsxExpression) ||
		isEventHandlerProperty
}

// isLiteralKey is `key.type === 'Literal'` for a non-computed property key.
func isLiteralKey(key *ast.Node) bool {
	switch key.Kind {
	case ast.KindStringLiteral, ast.KindNumericLiteral, ast.KindBigIntLiteral:
		return true
	}
	return false
}

// propertyKeyString is `key.type === 'Identifier' ? key.name : String(key.value)`;
// numeric keys yield "" (see DIVERGENCES: they can never match /^on[A-Z]/).
func propertyKeyString(key *ast.Node) string {
	switch key.Kind {
	case ast.KindIdentifier, ast.KindStringLiteral:
		return key.Text()
	}
	return ""
}

// matchesOnUppercase is `/^on[A-Z]/.test(s)`.
func matchesOnUppercase(s string) bool {
	return len(s) >= 3 && s[0] == 'o' && s[1] == 'n' && s[2] >= 'A' && s[2] <= 'Z'
}

// Checks if an expression has side effects (function calls, new expressions, assignments).
// Used to distinguish selector parameters from simple value transformations.
func hasSideEffects(node *ast.Node) bool {
	node = sonar.Unparen(node)
	if node == nil {
		return false
	}
	switch node.Kind {
	case ast.KindCallExpression:
		// `a?.b()` is a ChainExpression and `import(x)` an ImportExpression in ESTree
		return !sonar.HasChainExpressionParent(node) && node.Expression().Kind != ast.KindImportKeyword
	case ast.KindNewExpression, ast.KindYieldExpression, ast.KindAwaitExpression:
		return true
	case ast.KindPostfixUnaryExpression:
		// UpdateExpression
		return true
	case ast.KindPrefixUnaryExpression:
		operator := node.AsPrefixUnaryExpression().Operator
		if operator == ast.KindPlusPlusToken || operator == ast.KindMinusMinusToken {
			// UpdateExpression
			return true
		}
		// UnaryExpression
		return hasSideEffects(node.AsPrefixUnaryExpression().Operand)
	case ast.KindDeleteExpression:
		// UnaryExpression with operator 'delete'
		return true
	case ast.KindTypeOfExpression, ast.KindVoidExpression:
		// UnaryExpression
		return hasSideEffects(node.Expression())
	case ast.KindBinaryExpression:
		if sonar.IsAssignmentExpression(node) {
			return true
		}
		// SequenceExpression (some of its expressions), LogicalExpression, BinaryExpression
		binary := node.AsBinaryExpression()
		return hasSideEffects(binary.Left) || hasSideEffects(binary.Right)
	case ast.KindConditionalExpression:
		conditional := node.AsConditionalExpression()
		return hasSideEffects(conditional.WhenTrue) || hasSideEffects(conditional.WhenFalse)
	case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
		if sonar.HasChainExpressionParent(node) {
			// ChainExpression
			return false
		}
		return hasSideEffects(sonar.MemberObject(node))
	case ast.KindArrayLiteralExpression:
		if !sonar.IsArrayExpression(node) {
			return false
		}
		return slices.ContainsFunc(node.AsArrayLiteralExpression().Elements.Nodes, func(el *ast.Node) bool {
			// holes are OmittedExpression (ESTree null)
			return el.Kind != ast.KindOmittedExpression && hasSideEffects(el)
		})
	case ast.KindObjectLiteralExpression:
		if sonar.IsDestructuringPattern(node) {
			return false
		}
		return slices.ContainsFunc(node.AsObjectLiteralExpression().Properties.Nodes, func(prop *ast.Node) bool {
			// prop.type !== 'SpreadElement' && hasSideEffects(prop.value); only a
			// `key: value` property has a value that can have side effects (shorthand
			// values are Identifiers, method values are FunctionExpressions).
			return prop.Kind == ast.KindPropertyAssignment && hasSideEffects(prop.Initializer())
		})
	}
	return false
}
