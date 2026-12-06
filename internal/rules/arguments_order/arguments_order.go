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
// Go translation of SonarJS rules/S2234/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S2234/javascript
//
// DIVERGENCES:
//   - Type information is always available under tsgolint (canResolveType is always
//     true), so the signature always comes from the checker. The non-TS branch
//     (resolveFromFunctionReference + extractFunctionParameters) is translated but
//     never runs. SonarJS's DefaultParserRuleTester cases exercise that branch;
//     the Go test runs them with types, see arguments_order_test.go.
//   - `services.tsNodeToESTreeNodeMap.get(signature.declaration)` is undefined for a
//     declaration outside the current file, and the ESTree node it returns for a
//     class/object method, accessor or constructor is a MethodDefinition/Property
//     without `params`. The Go rule reproduces both: no secondary location then
//     (estreeDeclarationParams).
//   - An ESTree parameter that carries decorators but no accessibility/readonly
//     modifier starts at its name in typescript-estree; the Go secondary location
//     uses the trimmed ParameterDeclaration range, which starts at the decorator.
//   - ESTree `ChainExpression` has no TS node. Where the TS code tests a node type
//     that a chain wrapper would hide (`a?.b` as a member snapshot or comparison
//     operand, an optional call as an `if` test, ternary branch, arrow body or
//     return argument) or a child slot (callee, member object, comparison operand,
//     e.g. `(a?.b)(x)`), the Go code checks sonar.HasChainExpressionParent on the
//     unparenthesised node: true only for the link that ends ESTree's maximal chain.
//   - A method, accessor or constructor is one TS node; it counts as ESTree's
//     `FunctionExpression` ancestor only when the call sits in its parameters or
//     body (not in its key or decorators). An object-literal method/accessor, a
//     PropertyAssignment, a ShorthandPropertyAssignment and a BindingElement of an
//     ObjectBindingPattern are ESTree `Property` ancestors.
//   - DIRECTIONAL_KEYWORD_PATTERN and CRYPTO_FUNCTION_PATTERN use the JS `i` flag
//     without `u`, whose case folding maps no non-ASCII character to ASCII. Go's
//     `(?i)` would also fold U+017F and U+212A to `s` / `k`, so the Go code lowers
//     ASCII letters by hand and matches case-sensitively. `\b`, `^` and `$` have the
//     same (ASCII, whole-input) meaning in both engines.
//   - The report uses the rule-local message id "argumentsOrder" (the TS rule
//     reports a raw message).

package arguments_order

import (
	"regexp"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// operand is what a compared operand reads: its lexical variable, or its name when
// it resolves to none (TS `Scope.Variable | string`). Comparable with ==.
type operand struct {
	variable *sonar.Variable
	name     string
}

func operandOf(variable *sonar.Variable, name string) operand {
	if variable != nil {
		return operand{variable: variable}
	}
	return operand{name: name}
}

// optionalName is `string | undefined`.
type optionalName struct {
	name    string
	defined bool
}

type functionSignature struct {
	params []optionalName
	// declaration is the ESTree declaration (nil for TS undefined); params holds
	// its ESTree `params`, nil when the ESTree node has none.
	declaration       *ast.Node
	declarationParams []*ast.Node
	hasParams         bool
}

func buildArgumentsOrderMessage(arg1 string, arg2 string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "argumentsOrder",
		Description: "Arguments '" + arg1 + "' and '" + arg2 + "' have the same names but not the same order as the function parameters.",
	}
}

func isComparisonOperator(kind ast.Kind) bool {
	// ['==', '!=', '===', '!==', '<', '<=', '>', '>=']
	switch kind {
	case ast.KindEqualsEqualsToken, ast.KindExclamationEqualsToken,
		ast.KindEqualsEqualsEqualsToken, ast.KindExclamationEqualsEqualsToken,
		ast.KindLessThanToken, ast.KindLessThanEqualsToken,
		ast.KindGreaterThanToken, ast.KindGreaterThanEqualsToken:
		return true
	}
	return false
}

// identifierName is `node.type === 'Identifier' ? node.name : undefined` for an
// ESTree expression (parentheses skipped).
func identifierName(node *ast.Node) (string, bool) {
	node = sonar.Unparen(node)
	if node != nil && node.Kind == ast.KindIdentifier {
		return node.Text(), true
	}
	return "", false
}

var ArgumentsOrderRule = rule.Rule{
	Name: "arguments-order",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		canResolveType := sonar.IsRequiredParserServices(ctx)

		/**
		 * Resolves a direct const snapshot of a member access to its base variable, so that
		 * `const m = a.length` makes `m` stand for the variable `a` in the initializer's scope.
		 * Only one level is followed, so no alias cycle can be entered.
		 */
		resolveMemberSnapshot := func(node *ast.Node) *sonar.Variable {
			node = sonar.Unparen(node)
			if node.Kind != ast.KindIdentifier {
				return nil
			}
			variable := sonar.GetVariableFromName(ctx, node.Text(), node)
			if variable == nil || len(variable.Defs) != 1 || variable.Defs[0].Type != sonar.DefinitionTypeVariable {
				return nil
			}
			definition := variable.Defs[0]
			if definition.Kind != "const" || definition.Node.Name().Kind != ast.KindIdentifier {
				return nil
			}
			snapshot := sonar.Init(definition.Node)
			if snapshot != nil &&
				sonar.GetUniqueWriteReference(variable) == snapshot &&
				// ESTree: `a?.length` is a ChainExpression, not a MemberExpression.
				!sonar.HasChainExpressionParent(snapshot) &&
				(sonar.IsDotNotation(snapshot) || sonar.IsIndexNotation(snapshot)) &&
				sonar.MemberObject(snapshot).Kind == ast.KindIdentifier {
				object := sonar.MemberObject(snapshot)
				return sonar.GetVariableFromName(ctx, object.Text(), object)
			}
			return nil
		}

		/**
		 * Identifies what an operand reads: its lexical variable, so that two same-named variables
		 * from different scopes never match, or its bare name when nothing declares it, so that
		 * implicit globals keep comparing as they did before scope resolution was introduced.
		 */
		// raw is the TS node in the ESTree slot, possibly parenthesised.
		var getOperand func(raw *ast.Node) (operand, bool)
		getOperand = func(raw *ast.Node) (operand, bool) {
			node := sonar.Unparen(raw)
			if node == nil || sonar.HasChainExpressionParent(node) {
				// ESTree ChainExpression: default branch.
				return operand{}, false
			}
			switch node.Kind {
			case ast.KindIdentifier:
				return operandOf(sonar.GetVariableFromName(ctx, node.Text(), node), node.Text()), true
			case ast.KindCallExpression:
				if node.Expression().Kind == ast.KindImportKeyword {
					// ESTree ImportExpression
					return operand{}, false
				}
				return getOperand(node.Expression())
			case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
				return getOperand(node.Expression())
			}
			return operand{}, false
		}

		/**
		 * Returns true when the enclosing `if` compares the two swapped arguments. The condition is
		 * then what selects the ordering, so passing them reversed is deliberate, e.g.
		 * `if (a.length < b.length) return f(b, a);`.
		 *
		 * Operands are resolved through member snapshots, so the idiomatic form that stores the
		 * lengths first reads the same as the inline one:
		 * `const m = a.length; const n = b.length; if (m < n) return f(b, a);`.
		 */
		areComparedArguments := func(argumentNames [2]string, node *ast.Node) bool {
			checkComparedArguments := func(lhs *ast.Node, rhs *ast.Node) bool {
				// A side stands both for what it reads and for what it snapshots, since either can be the
				// argument being ordered: `if (m < n) f(b, a)` compares through the snapshots of `a` and
				// `b`, while `if (x < y) f(y, x)` compares the arguments themselves.
				var sides [2][]operand
				for i, side := range []*ast.Node{lhs, rhs} {
					var operands []operand
					if op, ok := getOperand(side); ok {
						operands = append(operands, op)
					}
					if snapshot := resolveMemberSnapshot(side); snapshot != nil {
						operands = append(operands, operand{variable: snapshot})
					}
					sides[i] = operands
				}
				first := operandOf(sonar.GetVariableFromName(ctx, argumentNames[0], node), argumentNames[0])
				second := operandOf(sonar.GetVariableFromName(ctx, argumentNames[1], node), argumentNames[1])
				includes := func(operands []operand, op operand) bool {
					for _, o := range operands {
						if o == op {
							return true
						}
					}
					return false
				}
				// Each argument must be matched by a different side, otherwise a condition comparing two
				// members of the same object would pass, e.g. `if (a.length < a.byteLength) f(b, a)`.
				return (includes(sides[0], first) && includes(sides[1], second)) ||
					(includes(sides[0], second) && includes(sides[1], first))
			}
			var maybeIfStmt *ast.Node
			for ancestor := node.Parent; ancestor != nil; ancestor = ancestor.Parent {
				if ancestor.Kind == ast.KindIfStatement {
					maybeIfStmt = ancestor
					break
				}
			}
			if maybeIfStmt != nil {
				test := unwrapNegation(sonar.Unparen(maybeIfStmt.AsIfStatement().Expression))
				switch test.Kind {
				case ast.KindBinaryExpression:
					binExpr := test.AsBinaryExpression()
					if isComparisonOperator(binExpr.OperatorToken.Kind) {
						// raw operands: getOperand needs the TS slot to detect a ChainExpression.
						lhs, rhs := binExpr.Left, binExpr.Right
						return checkComparedArguments(lhs, rhs)
					}
				case ast.KindCallExpression:
					callExpr := test
					// ESTree: an optional call is a ChainExpression, `import()` an ImportExpression.
					if sonar.HasChainExpressionParent(callExpr) || callExpr.Expression().Kind == ast.KindImportKeyword {
						break
					}
					if len(callExpr.Arguments()) == 1 && sonar.IsMemberExpression(sonar.Callee(callExpr)) &&
						!sonar.HasChainExpressionParent(sonar.Callee(callExpr)) {
						lhs, rhs := sonar.Callee(callExpr).Expression(), callExpr.Arguments()[0]
						return checkComparedArguments(lhs, rhs)
					}
				}
			}
			return false
		}

		/**
		 * Returns true when the detected argument swap is an intentional reversal wrapper.
		 *
		 * A reversal wrapper is an ArrowFunctionExpression or FunctionExpression with exactly
		 * 2 single-character identifier parameters (e.g. `a`, `b`, `x`, `y`) whose sole body
		 * is a single call that passes those same 2 parameters in swapped order,
		 * e.g. `(a, b) => compare(b, a)`.
		 *
		 * Requiring single-character parameter names ensures that only placeholder-style names
		 * are treated as intentional reversals. Meaningful names like `year` or `month` indicate
		 * that the swap is likely a bug rather than a deliberate comparator reversal.
		 */
		isIntentionalComparatorReversal := func(functionCall *ast.Node, arg1Name string, arg2Name string) bool {
			enclosingFunc := findEnclosingFunctionExpression(functionCall)

			if enclosingFunc == nil || len(enclosingFunc.Parameters()) != 2 {
				return false
			}

			params := enclosingFunc.Parameters()
			param0Name, ok0 := estreeIdentifierParamName(params[0])
			param1Name, ok1 := estreeIdentifierParamName(params[1])
			if !ok0 || !ok1 {
				return false
			}

			// Only suppress when parameter names are single-character placeholders like 'a', 'b', 'x', 'y'.
			// Meaningful names (e.g. 'year', 'month') suggest the swap is a real bug, not an intentional reversal.
			if sonar.UTF16Length(param0Name) > 1 || sonar.UTF16Length(param1Name) > 1 {
				return false
			}

			hasParamName := func(name string) bool { return name == param0Name || name == param1Name }
			if !hasParamName(arg1Name) || !hasParamName(arg2Name) {
				return false
			}

			// ESTree: an optional call is wrapped in a ChainExpression, which is then
			// the body / return argument instead of the call itself.
			isTheCall := func(node *ast.Node) bool {
				return node != nil && sonar.Unparen(node) == functionCall && !sonar.HasChainExpressionParent(functionCall)
			}
			body := enclosingFunc.Body()
			if body == nil {
				return false
			}
			if isTheCall(body) {
				return true
			}
			if body.Kind == ast.KindBlock {
				statements := body.Statements()
				if len(statements) == 1 &&
					statements[0].Kind == ast.KindReturnStatement &&
					isTheCall(statements[0].AsReturnStatement().Expression) {
					return true
				}
			}

			return false
		}

		// Returns true if the node is nested inside an object property whose key is a
		// directional keyword (e.g. 'rtl', 'ltr', 'reverse'). In such cases, parameter
		// swapping is intentional — it represents the opposite ordering for bidirectional
		// text handling or conditional reversal logic.
		isInDirectionalContext := func(node *ast.Node) bool {
			for ancestor := node.Parent; ancestor != nil; ancestor = ancestor.Parent {
				key := estreePropertyKey(ancestor)
				if key == nil {
					continue
				}
				if key.Kind == ast.KindIdentifier && matchesDirectionalKeyword(key.Text()) {
					return true
				}
				if key.Kind == ast.KindStringLiteral && matchesDirectionalKeyword(key.Text()) {
					return true
				}
			}
			return false
		}

		/**
		 * Returns true when the detected argument swap is in one branch of a ConditionalExpression,
		 * the other branch calls the same function with those arguments in the opposite (normal) order,
		 * AND the ternary condition itself is a comparison that involves both of those same arguments.
		 *
		 * This ensures the condition is actually selecting the correct ordering rather than being an
		 * unrelated boolean. For example:
		 *   `start < stop ? fn(start, stop) : fn(stop, start)` — suppressed (condition compares the pair)
		 *   `legacy ? fn(stop, start) : fn(start, stop)` — reported (condition unrelated to arg order)
		 */
		isIntentionalTernarySwap := func(functionCall *ast.Node, arg1Name string, arg2Name string) bool {
			// ESTree: the parent of an optional call is its ChainExpression.
			if sonar.HasChainExpressionParent(functionCall) {
				return false
			}
			parent := sonar.ESTreeParent(functionCall)

			if parent == nil || parent.Kind != ast.KindConditionalExpression {
				return false
			}

			conditional := parent.AsConditionalExpression()

			// Determine the "other" branch of the ternary
			var otherBranch *ast.Node
			if sonar.Unparen(conditional.WhenTrue) == functionCall {
				otherBranch = sonar.Unparen(conditional.WhenFalse)
			} else if sonar.Unparen(conditional.WhenFalse) == functionCall {
				otherBranch = sonar.Unparen(conditional.WhenTrue)
			}

			if otherBranch == nil || otherBranch.Kind != ast.KindCallExpression ||
				sonar.HasChainExpressionParent(otherBranch) || otherBranch.Expression().Kind == ast.KindImportKeyword {
				return false
			}

			otherCall := otherBranch

			// Both calls must target the same callee (by source text)
			if getText(ctx, sonar.Callee(functionCall)) != getText(ctx, sonar.Callee(otherCall)) {
				return false
			}

			if len(otherCall.Arguments()) != len(functionCall.Arguments()) {
				return false
			}

			// Find positions of arg1 and arg2 in the flagged call
			args := functionCall.Arguments()
			findIndex := func(name string) int {
				for i, a := range args {
					if n, ok := identifierName(a); ok && n == name {
						return i
					}
				}
				return -1
			}
			idx1 := findIndex(arg1Name)
			idx2 := findIndex(arg2Name)

			if idx1 < 0 || idx2 < 0 {
				return false
			}

			// In the other branch, those same positions must carry arg2 and arg1 (reversed)
			otherArgs := otherCall.Arguments()
			otherAtIdx1, ok1 := identifierName(otherArgs[idx1])
			otherAtIdx2, ok2 := identifierName(otherArgs[idx2])

			if !(ok1 && otherAtIdx1 == arg2Name && ok2 && otherAtIdx2 == arg1Name) {
				return false
			}

			// The ternary condition must itself compare the same argument pair. This ties the
			// suppression to condition-controlled ordering (e.g. `a < b ? fn(a, b) : fn(b, a)`)
			// rather than an arbitrary boolean selector (e.g. `flag ? fn(b, a) : fn(a, b)`).
			test := sonar.Unparen(conditional.Condition)
			if test.Kind != ast.KindBinaryExpression {
				return false
			}
			if !isComparisonOperator(test.AsBinaryExpression().OperatorToken.Kind) {
				return false
			}
			leftName, okLeft := identifierName(test.AsBinaryExpression().Left)
			rightName, okRight := identifierName(test.AsBinaryExpression().Right)
			if !okLeft || !okRight {
				return false
			}
			hasConditionName := func(name string) bool { return name == leftName || name == rightName }
			return hasConditionName(arg1Name) && hasConditionName(arg2Name)
		}

		resolveFromTSSignature := func(node *ast.Node) *functionSignature {
			signature := sonar.GetSignatureFromCallee(ctx, node)
			if signature != nil && signature.Declaration() != nil {
				var params []optionalName
				for _, param := range signature.Parameters() {
					params = append(params, optionalName{name: param.Name, defined: true})
				}
				// services.tsNodeToESTreeNodeMap.get(signature.declaration)
				declaration := signature.Declaration()
				result := &functionSignature{params: params}
				if ast.GetSourceFileOfNode(declaration) == ctx.SourceFile {
					result.declaration = declaration
					result.declarationParams, result.hasParams = estreeDeclarationParams(declaration)
				}
				return result
			}
			return nil
		}

		resolveFunctionDeclaration := func(node *ast.Node) *functionSignature {
			if canResolveType {
				return resolveFromTSSignature(node)
			}

			var functionDeclaration *ast.Node

			callee := sonar.Callee(node)
			if sonar.IsFunctionNode(callee) {
				functionDeclaration = callee
			} else if callee.Kind == ast.KindIdentifier {
				functionDeclaration = sonar.ResolveFromFunctionReference(ctx, callee)
			}

			if functionDeclaration == nil {
				return nil
			}

			return &functionSignature{
				params:            extractFunctionParameters(functionDeclaration),
				declaration:       functionDeclaration,
				declarationParams: functionDeclaration.Parameters(),
				hasParams:         true,
			}
		}

		haveCompatibleTypes := func(arg1 *ast.Node, arg2 *ast.Node) bool {
			if canResolveType {
				type1 := normalizeType(sonar.GetTypeAsString(ctx, sonar.Unparen(arg1)))
				type2 := normalizeType(sonar.GetTypeAsString(ctx, sonar.Unparen(arg2)))
				return type1 == type2
			}
			return true
		}

		getSwappedArgumentName := func(
			argumentNames []optionalName,
			functionParameters []optionalName,
			argumentName string,
			argumentIndex int,
			node *ast.Node,
		) (string, bool) {
			indexInFunctionDeclaration := -1
			for i, p := range functionParameters {
				if p.defined && p.name == argumentName {
					indexInFunctionDeclaration = i
					break
				}
			}
			if indexInFunctionDeclaration >= 0 && indexInFunctionDeclaration != argumentIndex {
				var potentiallySwappedArgument optionalName
				if indexInFunctionDeclaration < len(argumentNames) {
					potentiallySwappedArgument = argumentNames[indexInFunctionDeclaration]
				}
				var parameterAtArgumentIndex optionalName
				if argumentIndex < len(functionParameters) {
					parameterAtArgumentIndex = functionParameters[argumentIndex]
				}
				if potentiallySwappedArgument.defined && potentiallySwappedArgument.name != "" &&
					parameterAtArgumentIndex.defined &&
					potentiallySwappedArgument.name == parameterAtArgumentIndex.name &&
					haveCompatibleTypes(
						node.Arguments()[argumentIndex],
						node.Arguments()[indexInFunctionDeclaration],
					) {
					return potentiallySwappedArgument.name, true
				}
			}
			return "", false
		}

		raiseIssue := func(arg1 string, arg2 string, signature *functionSignature, node *ast.Node) {
			loc := getParametersClauseLocation(ctx.SourceFile, node.Arguments())
			sonar.Report(
				ctx,
				sonar.ReportDescriptor{
					Message: buildArgumentsOrderMessage(arg1, arg2),
					Loc:     &loc,
				},
				getSecondaryLocations(ctx.SourceFile, signature),
			)
		}

		checkArguments := func(functionCall *ast.Node) {
			// Extract argument names first (cheap operation)
			args := functionCall.Arguments()
			argumentNames := make([]optionalName, len(args))
			for i, arg := range args {
				if name, ok := identifierName(arg); ok {
					argumentNames[i] = optionalName{name: name, defined: true}
				}
			}

			// Early exit: detecting swapped arguments requires at least 2 identifier arguments.
			// Skip expensive type resolution if there aren't enough identifiers to check.
			// This avoids a TypeScript performance issue where type inference for complex
			// destructuring patterns with nested defaults can have exponential complexity.
			identifierCount := 0
			for _, name := range argumentNames {
				if name.defined {
					identifierCount++
				}
			}
			if identifierCount < 2 {
				return
			}

			resolvedFunction := resolveFunctionDeclaration(functionCall)
			if resolvedFunction == nil {
				return
			}

			functionParameters := resolvedFunction.params

			if isCryptoCyclicRotation(functionCall, functionParameters) {
				return
			}

			for argumentIndex := 0; argumentIndex < len(argumentNames); argumentIndex++ {
				argumentName := argumentNames[argumentIndex]
				if argumentName.defined && argumentName.name != "" {
					swappedArgumentName, ok := getSwappedArgumentName(
						argumentNames,
						functionParameters,
						argumentName.name,
						argumentIndex,
						functionCall,
					)
					if ok && swappedArgumentName != "" &&
						!areComparedArguments([2]string{argumentName.name, swappedArgumentName}, functionCall) &&
						!isIntentionalComparatorReversal(functionCall, argumentName.name, swappedArgumentName) &&
						!isInDirectionalContext(functionCall) &&
						!isIntentionalTernarySwap(functionCall, argumentName.name, swappedArgumentName) {
						raiseIssue(argumentName.name, swappedArgumentName, resolvedFunction, functionCall)
						return
					}
				}
			}
		}

		return rule.RuleListeners{
			ast.KindNewExpression: func(node *ast.Node) {
				checkArguments(node)
			},
			ast.KindCallExpression: func(node *ast.Node) {
				// `import(...)` is an ESTree ImportExpression, not a CallExpression.
				if node.Expression().Kind == ast.KindImportKeyword {
					return
				}
				checkArguments(node)
			},
		}
	},
}

func getText(ctx rule.RuleContext, node *ast.Node) string {
	return scanner.GetSourceTextOfNodeFromSourceFile(ctx.SourceFile, node, false)
}

// findEnclosingFunctionExpression is
// `getAncestors(node).reverse().find(a => a.type === 'ArrowFunctionExpression' || a.type === 'FunctionExpression')`.
// A method, accessor or constructor stands for its ESTree FunctionExpression value
// only when node sits in its parameters or body.
func findEnclosingFunctionExpression(node *ast.Node) *ast.Node {
	prev := node
	for ancestor := node.Parent; ancestor != nil; prev, ancestor = ancestor, ancestor.Parent {
		switch ancestor.Kind {
		case ast.KindArrowFunction, ast.KindFunctionExpression:
			return ancestor
		case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor:
			if ancestor.Body() == nil {
				// TSEmptyBodyFunctionExpression / TSAbstractMethodDefinition
				continue
			}
			if prev == ancestor.Name() || prev.Kind == ast.KindDecorator {
				// ESTree: key and decorators belong to MethodDefinition / Property.
				continue
			}
			return ancestor
		}
	}
	return nil
}

// estreeIdentifierParamName returns the name of a parameter whose ESTree node is an
// Identifier (no default, no rest, no destructuring, no TSParameterProperty).
func estreeIdentifierParamName(param *ast.Node) (string, bool) {
	if param.Kind != ast.KindParameter {
		return "", false
	}
	decl := param.AsParameterDeclaration()
	if decl.DotDotDotToken != nil || decl.Initializer != nil {
		return "", false
	}
	if modifiers := param.Modifiers(); modifiers != nil {
		for _, modifier := range modifiers.Nodes {
			if modifier.Kind != ast.KindDecorator {
				// TSParameterProperty
				return "", false
			}
		}
	}
	name := param.Name()
	if name == nil || name.Kind != ast.KindIdentifier {
		return "", false
	}
	return name.Text(), true
}

// estreePropertyKey returns the ESTree `key` of node when node is an ESTree
// `Property`, nil otherwise. Computed keys are returned unparenthesised.
func estreePropertyKey(node *ast.Node) *ast.Node {
	var key *ast.Node
	switch node.Kind {
	case ast.KindPropertyAssignment, ast.KindShorthandPropertyAssignment:
		key = node.Name()
	case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor:
		if node.Parent == nil || node.Parent.Kind != ast.KindObjectLiteralExpression {
			return nil
		}
		key = node.Name()
	case ast.KindBindingElement:
		if node.Parent == nil || node.Parent.Kind != ast.KindObjectBindingPattern || node.AsBindingElement().DotDotDotToken != nil {
			// a rest element is an ESTree RestElement
			return nil
		}
		key = node.PropertyName()
		if key == nil {
			key = node.Name()
		}
	default:
		return nil
	}
	if key != nil && key.Kind == ast.KindComputedPropertyName {
		key = sonar.Unparen(key.AsComputedPropertyName().Expression)
	}
	return key
}

// estreeDeclarationParams returns the `params` of the ESTree node that
// typescript-estree maps a signature declaration of the current file to. Methods,
// accessors and constructors of classes and object literals map to a
// MethodDefinition / Property / TSAbstractMethodDefinition, which have no params.
func estreeDeclarationParams(declaration *ast.Node) ([]*ast.Node, bool) {
	switch declaration.Kind {
	case ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindArrowFunction,
		ast.KindMethodSignature, ast.KindCallSignature, ast.KindConstructSignature,
		ast.KindFunctionType, ast.KindConstructorType:
		return declaration.Parameters(), true
	case ast.KindGetAccessor, ast.KindSetAccessor:
		// TSMethodSignature in interfaces and type literals
		if declaration.Parent != nil &&
			(declaration.Parent.Kind == ast.KindInterfaceDeclaration || declaration.Parent.Kind == ast.KindTypeLiteral) {
			return declaration.Parameters(), true
		}
	}
	return nil, false
}

/**
 * `if (!(m >= n))` selects an ordering just as `if (m < n)` does, so the negation is transparent
 * for the purpose of deciding whether the condition compares the swapped pair.
 */
func unwrapNegation(node *ast.Node) *ast.Node {
	if node.Kind == ast.KindPrefixUnaryExpression && node.AsPrefixUnaryExpression().Operator == ast.KindExclamationToken {
		return sonar.Unparen(node.AsPrefixUnaryExpression().Operand)
	}
	return node
}

// /\b(rtl|ltr|reverse|flip|swap|forward|backward)\b/i, matched against the
// ASCII-lowered input (see DIVERGENCES).
var directionalKeywordPattern = regexp.MustCompile(`\b(rtl|ltr|reverse|flip|swap|forward|backward)\b`)

// /^(md[45]_?)?(ff|gg|hh|ii)$/i, matched against the ASCII-lowered input.
var cryptoFunctionPattern = regexp.MustCompile(`^(md[45]_?)?(ff|gg|hh|ii)$`)

const cryptoStateParamCount = 4

// asciiLower lowers A-Z only, as the JS non-unicode `i` flag folds no non-ASCII
// character onto an ASCII one.
func asciiLower(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, s)
}

func matchesDirectionalKeyword(s string) bool {
	return directionalKeywordPattern.MatchString(asciiLower(s))
}

func isCryptoCyclicRotation(functionCall *ast.Node, functionParameters []optionalName) bool {
	callee := sonar.Callee(functionCall)
	calleeName := ""
	if sonar.HasChainExpressionParent(callee) {
		// ESTree ChainExpression callee `(a?.ff)(...)`: neither Identifier nor MemberExpression.
	} else if callee.Kind == ast.KindIdentifier {
		calleeName = callee.Text()
	} else if sonar.IsMemberExpression(callee) && sonar.MemberProperty(callee).Kind == ast.KindIdentifier {
		calleeName = sonar.MemberProperty(callee).Text()
	}

	if calleeName == "" || !cryptoFunctionPattern.MatchString(asciiLower(calleeName)) {
		return false
	}

	args := functionCall.Arguments()
	if len(functionParameters) < cryptoStateParamCount || len(args) < cryptoStateParamCount {
		return false
	}

	// First 4 arguments must all be identifiers
	argNames := make([]string, 0, cryptoStateParamCount)
	for i := 0; i < cryptoStateParamCount; i++ {
		name, ok := identifierName(args[i])
		if !ok {
			return false
		}
		argNames = append(argNames, name)
	}

	// First 4 parameters must all be defined
	paramNames := functionParameters[:cryptoStateParamCount]
	for _, p := range paramNames {
		if !p.defined {
			return false
		}
	}

	// Check if args[0..3] are a cyclic rotation of params[0..3]
	for k := 1; k <= cryptoStateParamCount-1; k++ {
		every := true
		for i, arg := range argNames {
			if arg != paramNames[(i+k)%cryptoStateParamCount].name {
				every = false
				break
			}
		}
		if every {
			return true
		}
	}

	return false
}

func extractFunctionParameters(functionDeclaration *ast.Node) []optionalName {
	var result []optionalName
	for _, param := range functionDeclaration.Parameters() {
		identifiers := sonar.ResolveIdentifiers(param, false)
		if len(identifiers) == 1 && identifiers[0] != nil {
			result = append(result, optionalName{name: identifiers[0].Text(), defined: true})
		} else {
			result = append(result, optionalName{})
		}
	}
	return result
}

func getSecondaryLocations(file *ast.SourceFile, signature *functionSignature) []sonar.IssueLocation {
	if signature.declaration != nil && signature.hasParams && len(signature.declarationParams) > 0 {
		r := getParametersClauseLocation(file, signature.declarationParams)
		return []sonar.IssueLocation{sonar.ToSecondaryLocationRange(r, "Formal parameters")}
	}
	return nil
}

// getParametersClauseLocation spans from the start of the first ESTree node to the
// end of the last one (parentheses are not part of ESTree nodes).
func getParametersClauseLocation(file *ast.SourceFile, parameters []*ast.Node) core.TextRange {
	firstParam := utils.TrimNodeTextRange(file, sonar.Unparen(parameters[0]))
	lastParam := utils.TrimNodeTextRange(file, sonar.Unparen(parameters[len(parameters)-1]))
	return core.NewTextRange(firstParam.Pos(), lastParam.End())
}

func normalizeType(typeAsString string) string {
	switch typeAsString {
	case "String":
		return "string"
	case "Boolean":
		return "boolean"
	case "Number":
		return "number"
	default:
		return typeAsString
	}
}
