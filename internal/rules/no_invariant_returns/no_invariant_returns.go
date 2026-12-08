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
// Go translation of SonarJS rules/S3516/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S3516/javascript
//
// DIVERGENCES:
//   - Message id: the TS rule reports a raw `message`; the Go message id is the
//     rule-local "message".
//   - Type information is always available under tsgolint, so the TS rule, which
//     does not use types, behaves the same; no isRequiredParserServices guard is
//     needed.
//   - Code path analysis. The TS rule uses ESLint code paths (onCodePathStart,
//     onCodePathSegmentStart/End, codePath.thrownSegments) for two facts about a
//     function: the end of its body is reachable (an implicit return), and an
//     exception can leave it (thrownSegments.length > 0). The typescript-go binder
//     is NOT used: its constant folding differs from ESLint's (it folds if, ?:, &&,
//     || and does not skip parentheses). flowWalker (analyzeFlow) recomputes both
//     facts with ESLint's semantics over the function body:
//       * Only a Literal test (parentheses skipped) of while, do-while and for is
//         constant (a missing for test is true); if, ?:, && and || are never folded.
//       * return, throw, break and continue (with labels), labeled statements,
//         switch fallthrough, loops and try/catch/finally (CodePathState try
//         contexts: position try / catch / finally, getThrowContext, makeThrow,
//         makeFirstThrowablePathInTryBlock, the catch block starting a new thrown
//         context, thrown paths forwarded unconditionally through a `finally`
//         block in popTryContext, finally reachable from the normal, returned or
//         thrown paths) are modelled by hand. Unreachable code changes no state.
//       * Throwable nodes are those of ESLint 9.39: Identifier references
//         (isIdentifierReference, ported on TS parents), CallExpression, import(),
//         MemberExpression, NewExpression, YieldExpression.
//       * `break` / `continue` crossing a try/finally are plain jumps (not routed
//         through the finally block), as in ESLint, whose popTryContext forwards
//         only returned and thrown paths (checked against ESLint 9.39.0).
//   - ESLint creates a code path (and so a function context here) for Program,
//     functions, class static blocks and class field initialisers. Go creates
//     a context for the file, for the seven function kinds (only with a body) and
//     for static blocks. A class field initialiser has no context (no statement
//     can occur there outside a nested function), but flowWalker skips it, as it
//     skips function bodies and static blocks, so its throwable nodes never reach
//     an enclosing try.
//   - A method, accessor or constructor is the function node (ESTree
//     FunctionExpression child of MethodDefinition / Property): its computed key
//     and decorators are visited by the Go rule inside its function context
//     (ESLint: the enclosing one). For return statements and side effects this
//     cannot matter (no statement can occur there). For the thrown paths,
//     flowWalker visits a computed key in the enclosing flow, as ESLint does.
//     flowWalker does not visit decorators, while ESLint does: a throwable call
//     in a decorator inside a try is not seen (not compared with ESLint, whose
//     default parser cannot parse decorators).
//   - `ExpressionStatement > CallExpression` and `> AssignmentExpression`: the
//     parent is the ESTree parent (parentheses skipped). A call ending an
//     optional chain (`a?.b();`) sits under a ChainExpression in ESTree and
//     does not match; `import(...)` is an ImportExpression and does not match.
//   - `expressionStatement.expression.type === 'CallExpression'` follows the same
//     two rules (an optional-chain call or import() is not a CallExpression).
//   - FUNCTION_NODES (FunctionDeclaration, FunctionExpression,
//     ArrowFunctionExpression) is sonar.IsFunctionNode: a method, accessor or
//     constructor is the FunctionExpression of its MethodDefinition.
//   - Literal values (`Literal.value`) are modelled by literalValue: numbers
//     (jsnum.FromString of the numeric literal), strings (cooked), booleans,
//     null, bigints (normalised decimal text) and regular expressions. `===`
//     is literalValue.equal: NaN is never equal to itself, +0 equals -0, two
//     regular expression literals are equal only when they are the same node
//     (the same RegExp object), a bigint never equals a number. A template
//     literal without substitution is an ESTree TemplateLiteral, not a Literal,
//     and has no literal value.
//   - Number(x), Boolean(x), typeof x, ~x are computed for those value kinds as
//     JavaScript does (a regular expression converts to NaN; a bigint converts
//     to a float64, so `-1n` is the number -1 as in TS).
//   - getLiteralValue follows `const a = b; const b = a`-style initialiser
//     cycles forever in TS (stack overflow, RangeError). Go keeps the set of
//     variables being resolved and returns undefined on a cycle instead of
//     crashing the process.
//   - isIdentifierReference (ESLint code-path-analyzer) is ported on TS parents:
//     the ESTree parent of a declaration name or pattern element maps to the TS
//     declaration, binding element, parameter or property node. JSX identifiers
//     (ESTree JSXIdentifier) are not Identifiers and are skipped.
//   - The TS test file runs without type information (NoTypeCheckingRuleTester).
//     The Go tests run typed; the rule does not use types.

package no_invariant_returns

import (
	"math"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/jsnum"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

type branchFrame struct {
	hasSideEffect bool
	hasReturn     bool
}

type tryPosition int

const (
	tryPositionTry tryPosition = iota
	tryPositionCatch
	tryPositionFinally
)

// tryContext is ESLint's CodePathState try context, reduced to what
// codePath.thrownSegments and the reachability of `finally` need.
type tryContext struct {
	position     tryPosition
	hasFinalizer bool
	// thrownForkContext is not empty.
	thrown bool
	// returnedForkContext is not empty.
	returned bool
}

type functionContext struct {
	containsReturnWithoutValue       bool
	returnStatements                 []*ast.Node
	branchStack                      []*branchFrame
	hasSideEffectOnlyBranch          bool
	hasSideEffectBranchWithReturn    bool
	hasReturnBranchWithoutSideEffect bool
}

type singleWriteVariable struct {
	variable       *sonar.Variable
	initExpression *ast.Node
}

type literalKind int

const (
	literalNumber literalKind = iota
	literalString
	literalNull
	literalBoolean
	literalBigInt
	literalRegExp
)

// literalValue is the TS `LiteralValue = number | RegExp | string | null | boolean | bigint`.
type literalValue struct {
	kind literalKind
	num  float64
	str  string // string value, or the normalised bigint text ("12n")
	b    bool
	// the node holding the RegExp object (identity).
	regexp *ast.Node
}

// equal is `a === b`.
func (a literalValue) equal(b literalValue) bool {
	if a.kind != b.kind {
		return false
	}
	switch a.kind {
	case literalNumber:
		return a.num == b.num
	case literalString, literalBigInt:
		return a.str == b.str
	case literalBoolean:
		return a.b == b.b
	case literalRegExp:
		return a.regexp == b.regexp
	}
	return true // null
}

func buildMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "message",
		Description: "Refactor this function to not always return the same value.",
	}
}

var functionKinds = []ast.Kind{
	ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindArrowFunction,
	ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor,
}

var NoInvariantReturnsRule = rule.Rule{
	Name: "no-invariant-returns",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		// The context of the file (ESLint's Program code path) is the base.
		functionContextStack := []*functionContext{{}}
		current := func() *functionContext {
			return functionContextStack[len(functionContextStack)-1]
		}

		checkInvariantReturnStatements := func(node *ast.Node, functionContext *functionContext) {
			if functionContext == nil || hasDifferentReturnTypes(node, functionContext) {
				return
			}

			returnedValues := make([]*ast.Node, 0, len(functionContext.returnStatements))
			for _, returnStatement := range functionContext.returnStatements {
				returnedValues = append(returnedValues, returnArgument(returnStatement))
			}
			scope := sonar.GetScope(ctx, node)
			if areAllSameValue(returnedValues, scope) {
				_, hasFirstValue := getLiteralValue(returnedValues[0], scope)
				if !hasFirstValue && functionContext.hasSideEffectOnlyBranch {
					return
				}
				// Suppress literal invariant returns only when ALL branching returns are accompanied
				// by side effects (no pure-return branches exist). This distinguishes intentional
				// control flow (every branch does real work before returning the same literal) from
				// dead code (some branch returns the literal with no side effect).
				if hasFirstValue &&
					functionContext.hasSideEffectBranchWithReturn &&
					!functionContext.hasReturnBranchWithoutSideEffect {
					return
				}
				loc := sonar.GetMainFunctionTokenLocation(ctx.SourceFile, node, sonar.GetParent(ctx, node))
				secondaryLocations := make([]sonar.IssueLocation, 0, len(returnedValues))
				for _, returnedValue := range returnedValues {
					secondaryLocations = append(secondaryLocations,
						sonar.ToSecondaryLocation(ctx.SourceFile, returnedValue, "Returned value."))
				}
				sonar.Report(
					ctx,
					sonar.ReportDescriptor{
						Message: buildMessage(),
						Loc:     &loc,
					},
					secondaryLocations,
				)
			}
		}

		pushBranchFrame := func() {
			c := current()
			c.branchStack = append(c.branchStack, &branchFrame{})
		}

		popBranchFrame := func() {
			c := current()
			if len(c.branchStack) == 0 {
				return
			}
			frame := c.branchStack[len(c.branchStack)-1]
			c.branchStack = c.branchStack[:len(c.branchStack)-1]
			if frame.hasSideEffect && !frame.hasReturn {
				c.hasSideEffectOnlyBranch = true
			}
			if frame.hasSideEffect && frame.hasReturn {
				c.hasSideEffectBranchWithReturn = true
			}
			if frame.hasReturn && !frame.hasSideEffect {
				c.hasReturnBranchWithoutSideEffect = true
			}
		}

		recordSideEffect := func(node *ast.Node) {
			c := current()
			if len(c.branchStack) > 0 {
				c.branchStack[len(c.branchStack)-1].hasSideEffect = true
			}
			// Also handle bare statement branches where ExpressionStatement IS the branch body
			// (e.g. `if (x) doSomething()` — no BlockStatement is pushed for such a branch)
			exprStmt := sonar.GetParent(ctx, node)
			if exprStmt != nil && isBranchBody(exprStmt) {
				c.hasSideEffectOnlyBranch = true
			}
		}

		onFunctionEnter := func(node *ast.Node) {
			if !sonar.IsFunctionNode(node) {
				return
			}
			// onCodePathStart
			functionContextStack = append(functionContextStack, &functionContext{})
		}
		onFunctionExit := func(node *ast.Node) {
			if !sonar.IsFunctionNode(node) {
				return
			}
			checkInvariantReturnStatements(node, current())
			// onCodePathEnd
			functionContextStack = functionContextStack[:len(functionContextStack)-1]
		}

		listeners := rule.RuleListeners{
			ast.KindClassStaticBlockDeclaration: func(node *ast.Node) {
				functionContextStack = append(functionContextStack, &functionContext{})
			},
			rule.ListenerOnExit(ast.KindClassStaticBlockDeclaration): func(node *ast.Node) {
				functionContextStack = functionContextStack[:len(functionContextStack)-1]
			},
			ast.KindReturnStatement: func(node *ast.Node) {
				currentContext := current()
				argument := returnArgument(node)
				currentContext.containsReturnWithoutValue =
					currentContext.containsReturnWithoutValue || argument == nil
				currentContext.returnStatements = append(currentContext.returnStatements, node)
				if len(currentContext.branchStack) > 0 {
					currentContext.branchStack[len(currentContext.branchStack)-1].hasReturn = true
				}
			},
			ast.KindBlock: func(node *ast.Node) {
				if isBranchBody(node) {
					pushBranchFrame()
				}
			},
			rule.ListenerOnExit(ast.KindBlock): func(node *ast.Node) {
				if isBranchBody(node) {
					popBranchFrame()
				}
			},
			ast.KindCaseClause:                         func(node *ast.Node) { pushBranchFrame() },
			rule.ListenerOnExit(ast.KindCaseClause):    func(node *ast.Node) { popBranchFrame() },
			ast.KindDefaultClause:                      func(node *ast.Node) { pushBranchFrame() },
			rule.ListenerOnExit(ast.KindDefaultClause): func(node *ast.Node) { popBranchFrame() },
			// 'ExpressionStatement > CallExpression'
			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					return
				}
				if isDirectExpressionOfStatement(ctx, node) {
					recordSideEffect(node)
				}
			},
			// 'ExpressionStatement > AssignmentExpression'
			ast.KindBinaryExpression: func(node *ast.Node) {
				if sonar.IsAssignmentExpression(node) && isDirectExpressionOfStatement(ctx, node) {
					recordSideEffect(node)
				}
			},
		}
		for _, kind := range functionKinds {
			listeners[kind] = onFunctionEnter
			listeners[rule.ListenerOnExit(kind)] = onFunctionExit
		}
		return listeners
	},
}

// returnArgument is ESTree `ReturnStatement.argument` (parentheses skipped);
// nil for `return;`.
func returnArgument(returnStatement *ast.Node) *ast.Node {
	return sonar.Unparen(returnStatement.Expression())
}

// isDirectExpressionOfStatement is the selector `ExpressionStatement > X` for a
// call or assignment: the ESTree parent is an ExpressionStatement, which is not
// the case under a ChainExpression.
func isDirectExpressionOfStatement(ctx rule.RuleContext, node *ast.Node) bool {
	if sonar.HasChainExpressionParent(node) {
		return false
	}
	parent := sonar.GetParent(ctx, node)
	return parent != nil && parent.Kind == ast.KindExpressionStatement
}

func hasDifferentReturnTypes(node *ast.Node, functionContext *functionContext) bool {
	if functionContext.containsReturnWithoutValue || len(functionContext.returnStatements) <= 1 {
		return true
	}
	// hasImplicitReturn (the end of the function is reachable) or
	// codePath.thrownSegments.length > 0: computed by the ESLint-semantics walk.
	hasImplicitReturn, hasThrownSegments := analyzeFlow(node)
	return hasImplicitReturn || hasThrownSegments
}

func areAllSameValue(returnedValues []*ast.Node, scope *sonar.Scope) bool {
	firstReturnedValue := returnedValues[0]
	firstValue, hasFirstValue := getLiteralValue(firstReturnedValue, scope)
	if hasFirstValue {
		for _, returnedValue := range returnedValues[1:] {
			value, ok := getLiteralValue(returnedValue, scope)
			if !ok || !value.equal(firstValue) {
				return false
			}
		}
		return true
	} else if firstReturnedValue.Kind == ast.KindIdentifier {
		singleWriteVariable := getSingleWriteDefinition(firstReturnedValue.Text(), scope)
		if singleWriteVariable != nil {
			readReferenceIdentifiers := map[*ast.Node]struct{}{}
			for _, ref := range referencesAfterFirst(singleWriteVariable.variable) {
				readReferenceIdentifiers[ref.Identifier] = struct{}{}
			}
			for _, returnedValue := range returnedValues {
				if _, ok := readReferenceIdentifiers[returnedValue]; !ok {
					return false
				}
			}
			return true
		}
	}
	return false
}

// referencesAfterFirst is `variable.references.slice(1)`.
func referencesAfterFirst(variable *sonar.Variable) []*sonar.Reference {
	if len(variable.References) == 0 {
		return nil
	}
	return variable.References[1:]
}

func getSingleWriteDefinition(variableName string, scope *sonar.Scope) *singleWriteVariable {
	variable := scope.FindVariable(variableName)
	if variable != nil {
		for _, ref := range referencesAfterFirst(variable) {
			if ref.IsWrite() || isPossibleObjectUpdate(ref) {
				return nil
			}
		}
		var initExpression *ast.Node
		if len(variable.Defs) == 1 && variable.Defs[0].Type == sonar.DefinitionTypeVariable {
			initExpression = sonar.Init(variable.Defs[0].Node)
		}
		return &singleWriteVariable{variable: variable, initExpression: initExpression}
	}
	return nil
}

func isPossibleObjectUpdate(ref *sonar.Reference) bool {
	expressionStatement := sonar.FindFirstMatchingAncestor(ref.Identifier, func(n *ast.Node) bool {
		return n.Kind == ast.KindExpressionStatement || sonar.IsFunctionNode(n)
	})

	// To avoid FP, we consider method calls as write operations, since we do not know whether they will
	// update the object state or not.
	if expressionStatement == nil || expressionStatement.Kind != ast.KindExpressionStatement {
		return false
	}
	if sonar.IsElementWrite(expressionStatement, ref, true) {
		return true
	}
	expression := sonar.Unparen(expressionStatement.Expression())
	return expression.Kind == ast.KindCallExpression &&
		expression.Expression().Kind != ast.KindImportKeyword &&
		!sonar.HasChainExpressionParent(expression)
}

func getLiteralValue(returnedValue *ast.Node, scope *sonar.Scope) (literalValue, bool) {
	return getLiteralValueRec(returnedValue, scope, map[*sonar.Variable]struct{}{})
}

// getLiteralValueRec is getLiteralValue; resolving holds the variables whose
// initialiser is being resolved (see DIVERGENCES: initialiser cycles).
func getLiteralValueRec(returnedValue *ast.Node, scope *sonar.Scope, resolving map[*sonar.Variable]struct{}) (literalValue, bool) {
	returnedValue = sonar.Unparen(returnedValue)
	switch returnedValue.Kind {
	case ast.KindStringLiteral:
		return literalValue{kind: literalString, str: returnedValue.Text()}, true
	case ast.KindNumericLiteral:
		return literalValue{kind: literalNumber, num: float64(jsnum.FromString(returnedValue.Text()))}, true
	case ast.KindBigIntLiteral:
		return literalValue{kind: literalBigInt, str: returnedValue.Text()}, true
	case ast.KindTrueKeyword:
		return literalValue{kind: literalBoolean, b: true}, true
	case ast.KindFalseKeyword:
		return literalValue{kind: literalBoolean, b: false}, true
	case ast.KindNullKeyword:
		return literalValue{kind: literalNull}, true
	case ast.KindRegularExpressionLiteral:
		return literalValue{kind: literalRegExp, regexp: returnedValue}, true
	case ast.KindPrefixUnaryExpression:
		operator := returnedValue.AsPrefixUnaryExpression().Operator
		switch operator {
		case ast.KindMinusToken, ast.KindPlusToken, ast.KindTildeToken, ast.KindExclamationToken:
		default:
			// `++x` and `--x` are UpdateExpressions
			return literalValue{}, false
		}
		innerReturnedValue, ok := getLiteralValueRec(returnedValue.AsPrefixUnaryExpression().Operand, scope, resolving)
		if !ok {
			return literalValue{}, false
		}
		return evaluateUnaryLiteralExpression(operator, innerReturnedValue)
	case ast.KindTypeOfExpression:
		innerReturnedValue, ok := getLiteralValueRec(returnedValue.Expression(), scope, resolving)
		if !ok {
			return literalValue{}, false
		}
		return literalValue{kind: literalString, str: typeOf(innerReturnedValue)}, true
	case ast.KindIdentifier:
		singleWriteVariable := getSingleWriteDefinition(returnedValue.Text(), scope)
		if singleWriteVariable != nil && singleWriteVariable.initExpression != nil {
			if _, cycle := resolving[singleWriteVariable.variable]; cycle {
				return literalValue{}, false
			}
			resolving[singleWriteVariable.variable] = struct{}{}
			defer delete(resolving, singleWriteVariable.variable)
			return getLiteralValueRec(singleWriteVariable.initExpression, scope, resolving)
		}
	}
	return literalValue{}, false
}

func evaluateUnaryLiteralExpression(operator ast.Kind, innerReturnedValue literalValue) (literalValue, bool) {
	switch operator {
	case ast.KindMinusToken:
		return literalValue{kind: literalNumber, num: -toNumber(innerReturnedValue)}, true
	case ast.KindPlusToken:
		return literalValue{kind: literalNumber, num: toNumber(innerReturnedValue)}, true
	case ast.KindTildeToken:
		return literalValue{kind: literalNumber, num: float64(jsnum.Number(toNumber(innerReturnedValue)).BitwiseNOT())}, true
	case ast.KindExclamationToken:
		return literalValue{kind: literalBoolean, b: !toBoolean(innerReturnedValue)}, true
	}
	return literalValue{}, false
}

// toNumber is `Number(value)`.
func toNumber(value literalValue) float64 {
	switch value.kind {
	case literalNumber:
		return value.num
	case literalString:
		return float64(jsnum.FromString(value.str))
	case literalNull:
		return 0
	case literalBoolean:
		if value.b {
			return 1
		}
		return 0
	case literalBigInt:
		return float64(jsnum.FromString(strings.TrimSuffix(value.str, "n")))
	}
	// A RegExp converts through its source text `/.../flags`, which is never a number.
	return math.NaN()
}

// toBoolean is `Boolean(value)`.
func toBoolean(value literalValue) bool {
	switch value.kind {
	case literalNumber:
		return value.num != 0 && !math.IsNaN(value.num)
	case literalString:
		return value.str != ""
	case literalNull:
		return false
	case literalBoolean:
		return value.b
	case literalBigInt:
		return value.str != "0n"
	}
	return true // RegExp
}

// typeOf is `typeof value`.
func typeOf(value literalValue) string {
	switch value.kind {
	case literalNumber:
		return "number"
	case literalString:
		return "string"
	case literalBoolean:
		return "boolean"
	case literalBigInt:
		return "bigint"
	}
	return "object" // null and RegExp
}

// isBranchBody returns true if the node is a direct branch body of a conditional or loop statement —
// i.e., the consequent/alternate of an IfStatement or the body of a loop.
// Used to push and pop branch frames on the stack when entering and exiting branches.
func isBranchBody(node *ast.Node) bool {
	parent := node.Parent
	if parent == nil {
		return false
	}
	if parent.Kind == ast.KindIfStatement {
		ifStatement := parent.AsIfStatement()
		return node == ifStatement.ThenStatement || node == ifStatement.ElseStatement
	}
	switch parent.Kind {
	case ast.KindWhileStatement, ast.KindDoStatement, ast.KindForStatement,
		ast.KindForInStatement, ast.KindForOfStatement:
		return node == parent.Statement()
	}
	return false
}

// isInJsxTagName reports whether node is (a part of) a JSX tag name, which ESTree
// models with JSXIdentifier / JSXMemberExpression / JSXNamespacedName.
func isInJsxTagName(node *ast.Node) bool {
	parent := node.Parent
	if parent == nil {
		return false
	}
	switch parent.Kind {
	case ast.KindJsxAttribute, ast.KindJsxNamespacedName:
		return true
	case ast.KindPropertyAccessExpression:
		return isInJsxTagName(parent)
	}
	return ast.IsJsxTagName(node)
}

// isIdentifierReference is `isIdentifierReference(node)` of ESLint's
// code-path-analyzer, on TS parents (the ESTree parent of the identifier is
// named in each comment).
func isIdentifierReference(node *ast.Node) bool {
	parent := node.Parent
	if parent == nil {
		return true
	}
	switch parent.Kind {
	case ast.KindLabeledStatement, ast.KindBreakStatement, ast.KindContinueStatement:
		// LabeledStatement, BreakStatement, ContinueStatement
		return false
	case ast.KindImportSpecifier, ast.KindImportClause, ast.KindNamespaceImport:
		// ImportSpecifier, ImportDefaultSpecifier, ImportNamespaceSpecifier
		return false
	case ast.KindParameter:
		// RestElement is not a reference; a plain parameter has the function as parent.
		return parent.AsParameterDeclaration().DotDotDotToken == nil || parent.Name() != node
	case ast.KindBindingElement:
		binding := parent.AsBindingElement()
		if binding.PropertyName == node {
			// Property key of an ObjectPattern, not computed, not shorthand.
			return false
		}
		if binding.Name() == node {
			if binding.DotDotDotToken != nil {
				// RestElement
				return false
			}
			if parent.Parent != nil && parent.Parent.Kind == ast.KindArrayBindingPattern &&
				binding.Initializer == nil {
				// ArrayPattern (an AssignmentPattern parent is a reference)
				return false
			}
		}
		return true
	case ast.KindVariableDeclaration:
		// VariableDeclarator.id, or the CatchClause parameter.
		return parent.Name() != node
	case ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindClassDeclaration, ast.KindClassExpression:
		return parent.Name() != node
	case ast.KindPropertyAssignment, ast.KindPropertyDeclaration, ast.KindMethodDeclaration,
		ast.KindGetAccessor, ast.KindSetAccessor:
		// Property / PropertyDefinition / MethodDefinition key (a computed key is a
		// ComputedPropertyName, never a direct Identifier child).
		return parent.Name() != node
	case ast.KindArrayLiteralExpression:
		// ArrayPattern of a destructuring assignment
		return !sonar.IsDestructuringPattern(parent)
	case ast.KindSpreadElement:
		// RestElement of a destructuring assignment
		return !(parent.Parent != nil && sonar.IsDestructuringPattern(parent.Parent))
	}
	return true
}

// jumpTarget is a loop, a switch or a labeled statement that `break` / `continue` can target.
type jumpTarget struct {
	labels    []string
	isLoop    bool
	isSwitch  bool
	broke     bool
	continued bool
}

// flowWalker computes, with ESLint's code path semantics, whether the end of a
// function is reachable and whether an exception can leave it
// (codePath.thrownSegments.length > 0).
type flowWalker struct {
	tries       []*tryContext
	targets     []*jumpTarget
	hasThrown   bool
	pendingLabs []string
}

// analyzeFlow returns (end of the function body reachable, thrownSegments > 0).
func analyzeFlow(fn *ast.Node) (bool, bool) {
	body := fn.Body()
	if body == nil || body.Kind != ast.KindBlock {
		return true, false
	}
	w := &flowWalker{}
	end := w.stmt(body, true)
	return end, w.hasThrown
}

// getThrowContext of ESLint's CodePathState; nil is the code path itself.
func (w *flowWalker) getThrowContext() *tryContext {
	for i := len(w.tries) - 1; i >= 0; i-- {
		context := w.tries[i]
		if context.position == tryPositionTry ||
			(context.hasFinalizer && context.position == tryPositionCatch) {
			return context
		}
	}
	return nil
}

// makeThrow of ESLint's CodePathState (the path is reachable).
func (w *flowWalker) makeThrow() {
	if context := w.getThrowContext(); context != nil {
		context.thrown = true
	} else {
		w.hasThrown = true
	}
}

// makeReturn: getReturnContext is the nearest try context with a finalizer that is
// not in its finally block.
func (w *flowWalker) makeReturn() {
	for i := len(w.tries) - 1; i >= 0; i-- {
		if w.tries[i].hasFinalizer && w.tries[i].position != tryPositionFinally {
			w.tries[i].returned = true
			return
		}
	}
}

// makeFirstThrowablePathInTryBlock of ESLint's CodePathState (the path is reachable).
func (w *flowWalker) makeFirstThrowablePathInTryBlock() {
	context := w.getThrowContext()
	if context == nil || context.position != tryPositionTry || context.thrown {
		return
	}
	context.thrown = true
}

func isFunctionLikeKind(kind ast.Kind) bool {
	switch kind {
	case ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindArrowFunction,
		ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor:
		return true
	}
	return false
}

// expr visits the throwable nodes of a reachable expression (or any non-control
// statement). Nested functions, class static blocks and class field initialisers
// have their own code path and are skipped; a computed key belongs to the
// enclosing path in ESLint.
func (w *flowWalker) expr(node *ast.Node) {
	if node == nil {
		return
	}
	switch node.Kind {
	case ast.KindClassStaticBlockDeclaration, ast.KindFunctionDeclaration,
		ast.KindFunctionExpression, ast.KindArrowFunction:
		return
	case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor,
		ast.KindPropertyDeclaration:
		if name := node.Name(); name != nil && name.Kind == ast.KindComputedPropertyName {
			w.expr(name.Expression())
		}
		return
	case ast.KindCallExpression, ast.KindNewExpression, ast.KindElementAccessExpression,
		ast.KindYieldExpression:
		w.makeFirstThrowablePathInTryBlock()
	case ast.KindPropertyAccessExpression:
		if !isInJsxTagName(node) {
			w.makeFirstThrowablePathInTryBlock()
		}
	case ast.KindIdentifier:
		if isIdentifierReference(node) && !isInJsxTagName(node) {
			w.makeFirstThrowablePathInTryBlock()
		}
	}
	node.ForEachChild(func(child *ast.Node) bool {
		w.expr(child)
		return false
	})
}

// constantTest is getBooleanValueIfSimpleConstant: only a Literal (parentheses
// skipped) is constant. A missing test of a `for` is true.
func constantTest(test *ast.Node) (value bool, isConstant bool) {
	if test == nil {
		return true, true
	}
	test = sonar.Unparen(test)
	if !sonar.IsLiteral(test) {
		return false, false
	}
	literal, ok := getLiteralValueRec(test, nil, nil)
	if !ok {
		return false, false
	}
	return toBoolean(literal), true
}

func (w *flowWalker) block(statements []*ast.Node, reach bool) bool {
	for _, statement := range statements {
		reach = w.stmt(statement, reach)
	}
	return reach
}

func (w *flowWalker) pushTarget(labels []string, isLoop, isSwitch bool) *jumpTarget {
	target := &jumpTarget{labels: labels, isLoop: isLoop, isSwitch: isSwitch}
	w.targets = append(w.targets, target)
	return target
}

func (w *flowWalker) popTarget() {
	w.targets = w.targets[:len(w.targets)-1]
}

func (w *flowWalker) findTarget(label *ast.Node, forContinue bool) *jumpTarget {
	for i := len(w.targets) - 1; i >= 0; i-- {
		target := w.targets[i]
		if label != nil {
			for _, l := range target.labels {
				if l == label.Text() {
					return target
				}
			}
		} else if target.isLoop || (!forContinue && target.isSwitch) {
			return target
		}
	}
	return nil
}

// stmt returns whether the end of the statement is reachable, given that its
// start is. An unreachable statement changes no state.
func (w *flowWalker) stmt(node *ast.Node, reach bool) bool {
	if !reach || node == nil {
		return false
	}
	labels := w.pendingLabs
	w.pendingLabs = nil
	switch node.Kind {
	case ast.KindBlock:
		return w.block(node.Statements(), reach)
	case ast.KindIfStatement:
		ifStatement := node.AsIfStatement()
		w.expr(ifStatement.Expression)
		thenEnd := w.stmt(ifStatement.ThenStatement, reach)
		elseEnd := reach
		if ifStatement.ElseStatement != nil {
			elseEnd = w.stmt(ifStatement.ElseStatement, reach)
		}
		return thenEnd || elseEnd
	case ast.KindReturnStatement:
		w.expr(node.Expression())
		w.makeReturn()
		return false
	case ast.KindThrowStatement:
		w.expr(node.Expression())
		w.makeThrow()
		return false
	case ast.KindBreakStatement:
		if target := w.findTarget(node.Label(), false); target != nil {
			target.broke = true
		}
		return false
	case ast.KindContinueStatement:
		if target := w.findTarget(node.Label(), true); target != nil {
			target.continued = true
		}
		return false
	case ast.KindLabeledStatement:
		labeled := node.AsLabeledStatement()
		labels = append(labels, labeled.Label.Text())
		switch inner := labeled.Statement; inner.Kind {
		case ast.KindLabeledStatement, ast.KindWhileStatement, ast.KindDoStatement, ast.KindForStatement,
			ast.KindForInStatement, ast.KindForOfStatement, ast.KindSwitchStatement:
			w.pendingLabs = labels
			return w.stmt(inner, reach)
		}
		target := w.pushTarget(labels, false, false)
		end := w.stmt(labeled.Statement, reach)
		w.popTarget()
		return end || target.broke
	case ast.KindWhileStatement:
		whileStatement := node.AsWhileStatement()
		w.expr(whileStatement.Expression)
		value, isConstant := constantTest(whileStatement.Expression)
		target := w.pushTarget(labels, true, false)
		w.stmt(whileStatement.Statement, !(isConstant && !value))
		w.popTarget()
		return !(isConstant && value) || target.broke
	case ast.KindDoStatement:
		doStatement := node.AsDoStatement()
		target := w.pushTarget(labels, true, false)
		bodyEnd := w.stmt(doStatement.Statement, reach)
		w.popTarget()
		testReach := bodyEnd || target.continued
		if testReach {
			w.expr(doStatement.Expression)
		}
		value, isConstant := constantTest(doStatement.Expression)
		return (testReach && !(isConstant && value)) || target.broke
	case ast.KindForStatement:
		forStatement := node.AsForStatement()
		w.expr(forStatement.Initializer)
		w.expr(forStatement.Condition)
		value, isConstant := constantTest(forStatement.Condition)
		target := w.pushTarget(labels, true, false)
		bodyEnd := w.stmt(forStatement.Statement, !(isConstant && !value))
		w.popTarget()
		if bodyEnd || target.continued {
			w.expr(forStatement.Incrementor)
		}
		return !(isConstant && value) || target.broke
	case ast.KindForInStatement, ast.KindForOfStatement:
		forInOf := node.AsForInOrOfStatement()
		w.expr(forInOf.Expression)
		w.expr(forInOf.Initializer)
		w.pushTarget(labels, true, false)
		w.stmt(forInOf.Statement, reach)
		w.popTarget()
		return true
	case ast.KindSwitchStatement:
		switchStatement := node.AsSwitchStatement()
		w.expr(switchStatement.Expression)
		target := w.pushTarget(labels, false, true)
		hasDefault := false
		previousEnd := false
		for _, clause := range switchStatement.CaseBlock.AsCaseBlock().Clauses.Nodes {
			if clause.Kind == ast.KindDefaultClause {
				hasDefault = true
			} else {
				w.expr(clause.Expression())
			}
			previousEnd = w.block(clause.Statements(), true)
		}
		w.popTarget()
		return previousEnd || target.broke || !hasDefault
	case ast.KindTryStatement:
		tryStatement := node.AsTryStatement()
		context := &tryContext{position: tryPositionTry, hasFinalizer: tryStatement.FinallyBlock != nil}
		w.tries = append(w.tries, context)
		tryEnd := w.stmt(tryStatement.TryBlock, reach)
		catchEnd := false
		if tryStatement.CatchClause != nil {
			// makeCatchBlock: the thrown paths of the try block and its end reach the
			// catch block; a new, empty thrown context starts.
			catchReach := tryEnd || context.thrown
			context.position = tryPositionCatch
			context.thrown = false
			catchEnd = w.stmt(tryStatement.CatchClause.AsCatchClause().Block, catchReach)
		}
		normalEnd := tryEnd || catchEnd
		if tryStatement.FinallyBlock != nil {
			finallyReach := normalEnd || context.thrown || context.returned
			context.position = tryPositionFinally
			finallyEnd := w.stmt(tryStatement.FinallyBlock, finallyReach)
			w.tries = w.tries[:len(w.tries)-1]
			// popTryContext: the thrown paths leave through the finally block.
			if context.thrown {
				w.makeThrow()
			}
			return finallyEnd && normalEnd
		}
		w.tries = w.tries[:len(w.tries)-1]
		return normalEnd
	}
	w.expr(node)
	return true
}
