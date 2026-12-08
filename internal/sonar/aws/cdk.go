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
// Go translation of SonarJS rules/helpers/aws/cdk.ts (master @ 7d097df4).
//
// Ported symbols: FullyQualifiedName (type), AwsCdkConsumer / AwsCdkCallback (as
// Consumer), AwsCdkConsumerMap (as []ConsumerEntry), AwsCdkTemplate (as Template
// and StaticTemplate), AwsCdkCheckArguments (as CheckArguments), getMessageAtPos
// (internal), getNodeToReport (internal), traverseProperties (internal),
// disallowedValue (internal), getLiteralValue (as GetLiteralValue),
// disallowedFQNs (internal), isMethodCall (internal), normalizeFQN (as
// NormalizeFQN). `isUnresolved` of helpers/ast.ts is not in package sonar yet
// (CONTRACT.md section 10); it is ported here as the private isUnresolved, which
// stays private to this package.
//
// DIVERGENCES:
//   - Nodes are typescript-go nodes; see CONTRACT.md for the ESTree mapping. Every node
//     taken from the AST (callee, argument, property value, array element) is
//     unparenthesised before it is compared, returned or reported, so a report range
//     equals the ESTree range.
//   - Rule metadata does not exist in a Go rule: the `meta` parameter of AwsCdkTemplate
//     is dropped and the template returns a rule.Rule with the name given by the caller.
//     Message ids are not looked up in `meta.messages`: callers pass a
//     rule.RuleMessage wherever the TS passes a messageId.
//   - `messageId: string | string[]` becomes `[]rule.RuleMessage`. A one-element slice
//     is the TS string form (that message is used for omitted and invalid values). With
//     two or more elements, index 0 is used for omitted values and index 1 for invalid
//     values; an index past the end uses the last element (TS would pass `undefined`).
//   - `AwsCdkConsumerMap` is an ordered slice of ConsumerEntry, not a map, so consumers
//     run in the order written (a JS object keeps insertion order, a Go map does not).
//     A TS object literal with a repeated key keeps only the last one; a repeated FQN
//     here runs both consumers.
//   - The TS union `function | AwsCdkCallback` is the one struct Consumer. A plain
//     function consumer is Consumer{NewExpression: f}. A struct whose CallExpression is
//     nil never matches a call expression (the TS type makes callExpression mandatory).
//   - Callbacks take the context first (`ctx rule.RuleContext`, by value), then the node:
//     `callback(ctx, node)` instead of `callback(node, ctx)`.
//   - AwsCdkCheckArguments' positional `silent` and `position` parameters are the
//     options WithSilent() and WithPosition(n). The returned checker returns the node to
//     report in silent mode (TS `estree.Node | undefined`); Checker.Consumer() adapts it
//     to a consumer that ignores the result, which is how the TS passes the checker
//     directly as a consumer function.
//   - `ValuesByType.primitives.valid/invalid` hold Go values: string, bool, float64 (or
//     int, converted), nil (JS null). They are compared as JS `===` against the literal's
//     value. A regex or bigint literal equals nothing. When `case_insensitive` is set and
//     the literal is a string, a non-string list entry never matches (TS would throw on
//     `value.toLowerCase()`).
//   - `ValuesByType.fqns` is its own type (FQNValues, string lists only, no
//     case_insensitive) because the TS only reads `valid` and `invalid` there.
//   - GetLiteralValue follows a chain of identifiers with a visited set, so
//     `const a = a` ends with nil instead of overflowing the stack.
//   - A callee whose fully qualified name is the empty string counts as resolved (TS
//     `fqn === undefined` is false for ''), as in the TS; a name that is empty is falsy
//     for disallowedFQNs and isUnresolved, as in the TS.
//   - For an object property that is a method or accessor, ESTree `Property.value` is a
//     FunctionExpression whose range starts at the parameter list; typescript-go has no
//     such node, so the report (and the node a silent checker returns) is the whole
//     member (name included). Consumers only reach this for a method-valued property
//     that is inspected, which the SonarJS fixtures do not do.
//   - `CallExpression` listeners skip `import(...)` (an ESTree ImportExpression).
//   - Template's listener is registered for both ast.KindNewExpression and
//     ast.KindCallExpression (`'NewExpression, CallExpression'` in the TS).

package aws

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/jsnum"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

const optionsArgumentPosition = 2

// FullyQualifiedName is a symbol fully qualified name, e.g. `aws-cdk-lib.aws_sns.Topic`.
type FullyQualifiedName = string

// Consumer is the callback set of one fully qualified name (TS `AwsCdkConsumer`).
//
//   - NewExpression runs for `new X(...)` where the callee's name equals the entry's FQN.
//   - CallExpression runs for a call `X(...)` whose callee's name matches (see
//     FunctionName and Methods); fqn is the normalised name of the callee.
//   - FunctionName, when set, makes the call match only `<FQN>.<FunctionName>`.
//   - Methods, when set (and FunctionName is not), makes the call match `<FQN>` followed
//     by a dotted sequence of names that are all in Methods (or empty).
//   - With neither, the call matches only the FQN itself.
type Consumer struct {
	FunctionName   string
	Methods        []string
	CallExpression func(ctx rule.RuleContext, expr *ast.Node, fqn string)
	NewExpression  func(ctx rule.RuleContext, expr *ast.Node)
}

// ConsumerEntry binds a fully qualified name (dashes are normalised to underscores) to
// its consumer. It is one `key: value` pair of the TS `AwsCdkConsumerMap`.
type ConsumerEntry struct {
	FQN      FullyQualifiedName
	Consumer Consumer
}

// NewConsumer is the TS function consumer `(expr, ctx) => void`: it only matches new
// expressions.
func NewConsumer(f func(ctx rule.RuleContext, expr *ast.Node)) Consumer {
	return Consumer{NewExpression: f}
}

// PrimitiveValues lists allowed (Valid) and forbidden (Invalid) literal values; see the
// DIVERGENCES block for the accepted Go types.
type PrimitiveValues struct {
	Invalid         []any
	Valid           []any
	CaseInsensitive bool
}

// FQNValues lists allowed and forbidden fully qualified names. Dashes in the names are
// normalised before comparison.
type FQNValues struct {
	Invalid []FullyQualifiedName
	Valid   []FullyQualifiedName
}

// ValuesByType is the TS `ValuesByType`. CustomChecker returns true when the value is
// not acceptable.
type ValuesByType struct {
	Primitives    *PrimitiveValues
	FQNs          *FQNValues
	CustomChecker func(ctx rule.RuleContext, node *ast.Node) bool
}

// Checker is the function returned by CheckArguments (TS `(expr, ctx) => Node | undefined`).
type Checker func(ctx rule.RuleContext, expr *ast.Node) *ast.Node

// Consumer adapts the checker to a new-expression callback that ignores the result.
func (c Checker) Consumer() func(ctx rule.RuleContext, expr *ast.Node) {
	return func(ctx rule.RuleContext, expr *ast.Node) { c(ctx, expr) }
}

// CallConsumer adapts the checker to a Consumer.CallExpression callback that ignores
// the result and the fqn, so `callExpression: AwsCdkCheckArguments(...)` is written
// `CallExpression: checker.CallConsumer()`.
func (c Checker) CallConsumer() func(ctx rule.RuleContext, expr *ast.Node, fqn string) {
	return func(ctx rule.RuleContext, expr *ast.Node, _ string) { c(ctx, expr) }
}

// Template is the Go form of `AwsCdkTemplate(factory, meta)`: a rule named name whose
// Run builds the consumers with factory (once per file) and calls them for each new or
// call expression whose callee has a matching fully qualified name.
func Template(name string, factory func(ctx rule.RuleContext) []ConsumerEntry) rule.Rule {
	return rule.Rule{
		Name: name,
		Run: func(ctx rule.RuleContext, _ any) rule.RuleListeners {
			return templateListeners(ctx, factory(ctx))
		},
	}
}

// StaticTemplate is the Go form of `AwsCdkTemplate(map, meta)` for a map that does not
// depend on the context.
func StaticTemplate(name string, entries []ConsumerEntry) rule.Rule {
	return Template(name, func(rule.RuleContext) []ConsumerEntry { return entries })
}

func templateListeners(ctx rule.RuleContext, entries []ConsumerEntry) rule.RuleListeners {
	// Expected names are normalized once per file.
	type normalized struct {
		fqn      string
		consumer Consumer
	}
	consumers := make([]normalized, len(entries))
	// Function consumers only match new expressions, so call expressions need no name
	// resolution unless an object consumer is registered.
	hasCallExpressionConsumers := false
	for i, entry := range entries {
		consumers[i] = normalized{NormalizeFQN(entry.FQN), entry.Consumer}
		if entry.Consumer.CallExpression != nil {
			hasCallExpressionConsumers = true
		}
	}
	listener := func(node *ast.Node) {
		isNew := node.Kind == ast.KindNewExpression
		if !isNew && node.Expression().Kind == ast.KindImportKeyword {
			return
		}
		for _, arg := range node.Arguments() {
			if arg.Kind == ast.KindSpreadElement {
				return
			}
		}
		if !isNew && !hasCallExpressionConsumers {
			return
		}
		// The callee's name does not depend on the consumer, and resolving it walks scopes and
		// imports, so it is resolved once per node. A callee without a name matches no consumer.
		raw, ok := sonar.GetFullyQualifiedName(ctx, node.Expression())
		if !ok {
			return
		}
		fqn := NormalizeFQN(raw)
		for _, c := range consumers {
			// As in the TS, a new expression whose name is not the entry's own name still
			// reaches callExpression when isMethodCall matches (`new LB.addListener()`).
			switch {
			case isNew && fqn == c.fqn:
				if c.consumer.NewExpression != nil {
					c.consumer.NewExpression(ctx, node)
				}
			case c.consumer.CallExpression != nil && isMethodCall(c.consumer, fqn, c.fqn):
				c.consumer.CallExpression(ctx, node, fqn)
			}
		}
	}
	return rule.RuleListeners{
		ast.KindNewExpression:  listener,
		ast.KindCallExpression: listener,
	}
}

func getMessageAtPos(messages []rule.RuleMessage, pos int) rule.RuleMessage {
	return messages[min(pos, len(messages)-1)]
}

type checkConfig struct {
	silent   bool
	position int
}

// CheckOption configures CheckArguments.
type CheckOption func(*checkConfig)

// WithSilent makes the checker return the conflicting node instead of reporting it
// (TS `silent = true`).
func WithSilent() CheckOption { return func(c *checkConfig) { c.silent = true } }

// WithPosition sets the position of the analysed argument (TS `position`, default 2,
// the third argument).
func WithPosition(position int) CheckOption { return func(c *checkConfig) { c.position = position } }

// CheckArguments is the Go form of `AwsCdkCheckArguments(messageId, needsProps,
// propertyName, values, silent, position)`.
//
// It analyses an argument of a new expression and checks the value of the property at
// propertyPath (several names traverse nested properties; an array at some level is
// searched element by element). It reports unless WithSilent is given, in which case
// the checker returns the node that would have been reported, or nil.
//
// messages: one message, or two (first for omitted values, second for invalid ones).
// needsProps: whether an omitted value is an issue. values may be nil.
func CheckArguments(messages []rule.RuleMessage, needsProps bool, propertyPath []string, values *ValuesByType, options ...CheckOption) Checker {
	if len(messages) == 0 {
		panic("aws.CheckArguments: at least one message is required")
	}
	if len(propertyPath) == 0 {
		panic("aws.CheckArguments: propertyPath must not be empty")
	}
	config := checkConfig{position: optionsArgumentPosition}
	for _, option := range options {
		option(&config)
	}
	silent := config.silent
	return func(ctx rule.RuleContext, expr *ast.Node) *ast.Node {
		var argument *ast.Node
		if args := expr.Arguments(); config.position >= 0 && config.position < len(args) {
			argument = sonar.Unparen(args[config.position])
		}

		// Argument not found or undefined
		if argument == nil || sonar.IsUndefined(argument) {
			if needsProps {
				callee := sonar.Callee(expr)
				if silent {
					return callee
				}
				ctx.ReportNode(callee, getMessageAtPos(messages, 0))
			}
			return nil
		}

		properties, early := traverseProperties(
			&nodeAndReport{node: argument, nodeToReport: argument},
			propertyPath,
			ctx,
			getMessageAtPos(messages, 0),
			needsProps,
			silent,
		)
		if early != nil {
			return early
		}
		for _, property := range properties {
			propertyValue := sonar.GetUniqueWriteUsageOrNode(ctx, sonar.PropertyValue(property.node), true)

			if isUnresolved(propertyValue, ctx) {
				continue
			}

			// Property is undefined or an empty array, which is the undefined equivalent
			// for properties with an array-form where we expect multiple nested values
			if sonar.IsUndefined(propertyValue) ||
				(sonar.IsArrayExpression(propertyValue) && len(propertyValue.AsArrayLiteralExpression().Elements.Nodes) == 0) {
				if needsProps {
					if silent {
						return getNodeToReport(property)
					}
					ctx.ReportNode(getNodeToReport(property), getMessageAtPos(messages, 0))
				}
				continue
			}

			invalid := getMessageAtPos(messages, 1)
			// Value is expected to be a primitive (string, number)
			if values != nil && values.Primitives != nil && disallowedValue(ctx, propertyValue, values.Primitives) {
				if silent {
					return getNodeToReport(property)
				}
				ctx.ReportNode(getNodeToReport(property), invalid)
			}
			// Value is expected to be an Identifier following a specific FQN
			if values != nil && values.FQNs != nil && disallowedFQNs(ctx, propertyValue, values.FQNs) {
				if silent {
					return getNodeToReport(property)
				}
				ctx.ReportNode(getNodeToReport(property), invalid)
			}
			// The value needs to be validated with a customized function
			if values != nil && values.CustomChecker != nil && values.CustomChecker(ctx, propertyValue) {
				if silent {
					return getNodeToReport(property)
				}
				ctx.ReportNode(getNodeToReport(property), invalid)
			}
		}
		return nil
	}
}

type nodeAndReport struct {
	node         *ast.Node
	nodeToReport *ast.Node
}

func isEstreeProperty(node *ast.Node) bool {
	return sonar.PropertyValue(node) != nil
}

func getNodeToReport(property *nodeAndReport) *ast.Node {
	if isEstreeProperty(property.nodeToReport) {
		return sonar.PropertyValue(property.nodeToReport)
	}
	return property.nodeToReport
}

func isObjectExpression(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindObjectLiteralExpression && !sonar.IsDestructuringPattern(node)
}

// traverseProperties, given an object expression, checks for [nested] attributes. If at
// some level an array is found, the search for next level properties is performed on each
// element of the array.
//
// It returns the nodes which have the given property path, or (nil, node) when silent
// and a conflict was found (the TS returns the conflicting node instead of the array).
func traverseProperties(
	node *nodeAndReport,
	propertyPath []string,
	ctx rule.RuleContext,
	message rule.RuleMessage,
	needsProp bool,
	silent bool,
) ([]*nodeAndReport, *ast.Node) {
	propertyName, nextElements := propertyPath[0], propertyPath[1:]
	var properties []*nodeAndReport
	var children []*nodeAndReport

	if isUnresolved(node.node, ctx) {
		return nil, nil
	}

	objExpr := sonar.GetValueOfExpression(ctx, node.node, isObjectExpression, true)

	if objExpr == nil {
		arrayExpr := sonar.GetValueOfExpression(ctx, node.node, sonar.IsArrayExpression, true)

		if arrayExpr == nil || len(arrayExpr.AsArrayLiteralExpression().Elements.Nodes) == 0 {
			if needsProp {
				if silent {
					return nil, node.nodeToReport
				}
				ctx.ReportNode(node.nodeToReport, message)
			}
			return nil, nil
		}

		for _, element := range arrayExpr.AsArrayLiteralExpression().Elements.Nodes {
			element = sonar.Unparen(element)
			elemObjExpr := sonar.GetValueOfExpression(ctx, element, isObjectExpression, true)
			if elemObjExpr != nil && element != nil {
				children = append(children, &nodeAndReport{node: elemObjExpr, nodeToReport: element})
			}
		}
	} else {
		children = append(children, &nodeAndReport{node: objExpr, nodeToReport: node.nodeToReport})
	}

	for _, child := range children {
		property, found := sonar.GetProperty(ctx, child.node, propertyName)
		if !found {
			continue
		}

		if property == nil {
			if needsProp {
				if silent {
					return nil, node.nodeToReport
				}
				ctx.ReportNode(node.nodeToReport, message)
			}
			continue
		}

		if len(nextElements) > 0 {
			if child.node == child.nodeToReport && objectHasProperty(child.node, property) {
				child.nodeToReport = sonar.PropertyValue(property)
			}
			child.node = sonar.PropertyValue(property)
			nextElementChildren, early := traverseProperties(child, nextElements, ctx, message, needsProp, silent)
			if early != nil {
				return nil, early
			}
			properties = append(properties, nextElementChildren...)
		} else {
			if child.node == child.nodeToReport && objectHasProperty(child.node, property) {
				child.nodeToReport = property
			}
			child.node = property
			properties = append(properties, child)
		}
	}
	return properties, nil
}

func objectHasProperty(object *ast.Node, property *ast.Node) bool {
	if !isObjectExpression(object) {
		return false
	}
	for _, candidate := range object.AsObjectLiteralExpression().Properties.Nodes {
		if candidate == property {
			return true
		}
	}
	return false
}

// unmatchable is the value of a regex or bigint literal: it equals nothing.
type unmatchable struct{}

// literalValue is the JS `literal.value` of an ESTree Literal as a Go value.
func literalValue(node *ast.Node) any {
	switch node.Kind {
	case ast.KindStringLiteral:
		return node.Text()
	case ast.KindNumericLiteral:
		return float64(jsnum.FromString(node.Text()))
	case ast.KindTrueKeyword:
		return true
	case ast.KindFalseKeyword:
		return false
	case ast.KindNullKeyword:
		return nil
	}
	return unmatchable{}
}

// primitiveEquals is JS `candidate === literal` (or its lower-cased form for a string
// literal when caseInsensitive). Candidates of a type that has no JS primitive
// equivalent never match.
func primitiveEquals(candidate any, literal any, caseInsensitive bool) bool {
	switch c := candidate.(type) {
	case int:
		candidate = float64(c)
	case string, bool, float64, nil:
	default:
		return false
	}
	if s, ok := literal.(string); ok && caseInsensitive {
		c, isString := candidate.(string)
		return isString && strings.ToLower(c) == strings.ToLower(s)
	}
	return candidate == literal
}

func disallowedValue(ctx rule.RuleContext, node *ast.Node, values *PrimitiveValues) bool {
	literal := GetLiteralValue(ctx, node)
	if literal == nil {
		return false
	}
	value := literalValue(literal)
	if len(values.Valid) > 0 {
		found := false
		for _, candidate := range values.Valid {
			if primitiveEquals(candidate, value, values.CaseInsensitive) {
				found = true
				break
			}
		}
		if !found {
			return true
		}
	}
	for _, candidate := range values.Invalid {
		if primitiveEquals(candidate, value, values.CaseInsensitive) {
			return true
		}
	}
	return false
}

// GetLiteralValue is the Go form of `getLiteralValue(ctx, node)`: the ESTree Literal node
// the expression is, or the one a chain of single-write identifiers leads to; nil
// (TS undefined) otherwise.
func GetLiteralValue(ctx rule.RuleContext, node *ast.Node) *ast.Node {
	seen := map[*ast.Node]struct{}{}
	for {
		node = sonar.Unparen(node)
		if node == nil {
			return nil
		}
		if sonar.IsLiteral(node) {
			return node
		}
		if !sonar.IsIdentifier(node) {
			return nil
		}
		if _, ok := seen[node]; ok {
			return nil
		}
		seen[node] = struct{}{}
		node = sonar.GetUniqueWriteUsage(ctx, node.Text(), node)
	}
}

func normalizeAll(fqns []FullyQualifiedName) []string {
	normalized := make([]string, len(fqns))
	for i, fqn := range fqns {
		normalized[i] = NormalizeFQN(fqn)
	}
	return normalized
}

func containsString(list []string, value string) bool {
	for _, candidate := range list {
		if candidate == value {
			return true
		}
	}
	return false
}

func disallowedFQNs(ctx rule.RuleContext, node *ast.Node, values *FQNValues) bool {
	raw, ok := sonar.GetFullyQualifiedName(ctx, node)
	normalizedFQN := NormalizeFQN(raw)
	present := ok && normalizedFQN != ""

	if len(values.Valid) > 0 && (!present || !containsString(normalizeAll(values.Valid), normalizedFQN)) {
		return true
	}
	return present && containsString(normalizeAll(values.Invalid), normalizedFQN)
}

func isMethodCall(callback Consumer, fqn string, expected string) bool {
	if callback.FunctionName != "" {
		return fqn == expected+"."+callback.FunctionName
	} else if callback.Methods != nil && strings.HasPrefix(fqn, expected) {
		methodNames := strings.Split(fqn[len(expected):], ".")
		for _, name := range methodNames {
			if name != "" && !containsString(callback.Methods, name) {
				return false
			}
		}
		return true
	}
	return fqn == expected
}

// NormalizeFQN is the Go form of `normalizeFQN(fqn)` for a name that exists: it replaces
// every dash with an underscore. For the optional form, call it on the name when
// sonar.GetFullyQualifiedName reports ok.
func NormalizeFQN(fqn FullyQualifiedName) FullyQualifiedName {
	return strings.ReplaceAll(fqn, "-", "_")
}

// isUnresolved is the Go form of `isUnresolved(node, ctx)` of helpers/ast.ts: a node is
// unresolved when it has no fully qualified name, is not `undefined`, and its root
// identifier is never written (an unknown or imported-from-nowhere symbol).
func isUnresolved(node *ast.Node, ctx rule.RuleContext) bool {
	node = sonar.Unparen(node)
	if node == nil {
		return false
	}
	if fqn, ok := sonar.GetFullyQualifiedName(ctx, node); ok && fqn != "" {
		return false
	}
	if sonar.IsUndefined(node) {
		return false
	}
	nodeToCheck := node
	// ESTree wraps the maximal optional chain in a ChainExpression, which is not a
	// MemberExpression: the walk stops there.
	for sonar.IsMemberExpression(nodeToCheck) && !sonar.HasChainExpressionParent(nodeToCheck) {
		nodeToCheck = sonar.Unparen(nodeToCheck.Expression())
	}
	if sonar.IsIdentifier(nodeToCheck) {
		variable := sonar.GetVariableFromName(ctx, nodeToCheck.Text(), node)
		if variable == nil {
			return true
		}
		for _, reference := range variable.References {
			if reference.IsWrite() {
				return false
			}
		}
		return true
	}
	return false
}
