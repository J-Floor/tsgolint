// Go port of eslint-plugin-unicorn's no-declarations-before-early-exit (MIT License, Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)).
// Disallow declarations before conditional early exits when they are only used after the exit.
//
// Gap: the upstream decides whether a branch always exits with ESLint's code
// path analysis. This port models it structurally: return, throw, break,
// continue, process.exit(), blocks, labels, loops whose condition is a literal
// or a `const` bound to one, try/catch (a catch is unreachable without a
// throwable point), switch fall-through, and static `if` conditions.
package unicorn_no_declarations_before_early_exit

import (
	"sort"
	"strconv"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_shared"
)

const messageID = "no-declarations-before-early-exit"

// branchAlwaysExits: every path through the branch leaves the enclosing code.
func branchAlwaysExits(c *checker.Checker, node *ast.Node) bool {
	return exitsNode(c, node, true)
}

// exitsNode: a break counts as an exit only when it leaves the branch itself, not the switch a clause is in.
func exitsNode(c *checker.Checker, node *ast.Node, breakExits bool) bool {
	switch node.Kind {
	case ast.KindReturnStatement, ast.KindThrowStatement, ast.KindContinueStatement:
		return true
	case ast.KindBreakStatement:
		return breakExits
	case ast.KindBlock:
		return exitsList(c, node.AsBlock().Statements.Nodes, breakExits)
	case ast.KindExpressionStatement:
		return unicorn_shared.IsProcessExitCall(node.AsExpressionStatement().Expression, c)
	case ast.KindIfStatement:
		statement := node.AsIfStatement()
		if value, known := staticCondition(c, statement.Expression); known {
			if value {
				return exitsNode(c, statement.ThenStatement, breakExits)
			}
			return statement.ElseStatement != nil && exitsNode(c, statement.ElseStatement, breakExits)
		}
		return statement.ElseStatement != nil && exitsNode(c, statement.ThenStatement, breakExits) && exitsNode(c, statement.ElseStatement, breakExits)
	case ast.KindLabeledStatement:
		statement := node.AsLabeledStatement()
		return exitsNode(c, statement.Statement, breakExits) && !containsLabeledBreak(statement.Statement, statement.Label.AsIdentifier().Text)
	case ast.KindWhileStatement:
		loop := node.AsWhileStatement()
		return isStaticallyTrue(c, loop.Expression) && !containsBreak(loop.Statement)
	case ast.KindDoStatement:
		loop := node.AsDoStatement()
		if isStaticallyTrue(c, loop.Expression) {
			return !containsBreak(loop.Statement)
		}
		return exitsNode(c, loop.Statement, false) && !containsBreak(loop.Statement) && !containsContinue(loop.Statement)
	case ast.KindForStatement:
		loop := node.AsForStatement()
		return (loop.Condition == nil || isStaticallyTrue(c, loop.Condition)) && !containsBreak(loop.Statement)
	case ast.KindTryStatement:
		statement := node.AsTryStatement()
		if statement.FinallyBlock != nil && exitsNode(c, statement.FinallyBlock, breakExits) {
			return true
		}
		if !exitsNode(c, statement.TryBlock, breakExits) {
			return false
		}
		// Without a throwable point in the try block, the catch clause is unreachable.
		return statement.CatchClause == nil || !mayThrow(c, statement.TryBlock) || exitsNode(c, statement.CatchClause.AsCatchClause().Block, breakExits)
	case ast.KindSwitchStatement:
		return switchExits(c, node.AsSwitchStatement().CaseBlock.AsCaseBlock().Clauses.Nodes)
	}
	return false
}

// switchExits: every entry into the switch leaves it. A clause without an exit falls through into the next one.
func switchExits(c *checker.Checker, clauses []*ast.Node) bool {
	hasDefault := false
	for _, clause := range clauses {
		if clause.Kind == ast.KindDefaultClause {
			hasDefault = true
		}
	}
	if !hasDefault {
		return false
	}
	fallsThroughExits := false
	for index := len(clauses) - 1; index >= 0; index-- {
		statements := clauses[index].Statements()
		switch {
		case exitsList(c, statements, false):
			fallsThroughExits = true
		case containsBreakIn(statements):
			fallsThroughExits = false
		default:
			// Nothing in the clause leaves it: control continues into the next clause.
			fallsThroughExits = fallsThroughExits && index < len(clauses)-1
		}
		if !fallsThroughExits {
			return false
		}
	}
	return true
}

// containsBreakIn: a break in the clause statements that leaves the switch.
func containsBreakIn(statements []*ast.Node) bool {
	for _, statement := range statements {
		if containsBreak(statement) {
			return true
		}
	}
	return false
}

// staticCondition: the truthiness of a literal, or of a `const` bound to a literal, when it is known.
func staticCondition(c *checker.Checker, node *ast.Node) (bool, bool) {
	node = unicorn_shared.Unparen(node)
	if node.Kind == ast.KindIdentifier {
		symbol := unicorn_shared.SymbolOfIdentifier(c, node)
		if symbol == nil || symbol.ValueDeclaration == nil || symbol.ValueDeclaration.Kind != ast.KindVariableDeclaration {
			return false, false
		}
		declaration := symbol.ValueDeclaration
		if declaration.Parent == nil || declaration.Parent.Flags&ast.NodeFlagsConst == 0 || declaration.Initializer() == nil {
			return false, false
		}
		return literalTruthiness(declaration.Initializer())
	}
	return literalTruthiness(node)
}

func literalTruthiness(node *ast.Node) (bool, bool) {
	node = unicorn_shared.Unparen(node)
	switch node.Kind {
	case ast.KindTrueKeyword:
		return true, true
	case ast.KindFalseKeyword, ast.KindNullKeyword:
		return false, true
	case ast.KindNumericLiteral:
		value, err := strconv.ParseFloat(node.AsNumericLiteral().Text, 64)
		return value != 0, err == nil
	case ast.KindStringLiteral:
		return node.AsStringLiteral().Text != "", true
	}
	return false, false
}

func isStaticallyTrue(c *checker.Checker, node *ast.Node) bool {
	value, known := staticCondition(c, node)
	return known && value
}

// containsBreak: a break that leaves the loop or switch the body belongs to, outside nested functions.
func containsBreak(body *ast.Node) bool {
	return jumpLeaves(body, ast.KindBreakStatement, false, isLoopOrSwitch)
}

// containsContinue: a continue that targets the loop the body belongs to.
func containsContinue(body *ast.Node) bool {
	return jumpLeaves(body, ast.KindContinueStatement, false, isLoop)
}

// jumpLeaves: an unlabeled jump of the kind that is not absorbed by a nested boundary. A labeled jump is treated as leaving.
func jumpLeaves(node *ast.Node, kind ast.Kind, nested bool, boundary func(*ast.Node) bool) bool {
	if node.Kind == kind && (node.Label() != nil || !nested) {
		return true
	}
	if unicorn_shared.IsFunction(node) {
		return false
	}
	childNested := nested || boundary(node)
	found := false
	node.ForEachChild(func(child *ast.Node) bool {
		if jumpLeaves(child, kind, childNested, boundary) {
			found = true
		}
		return found
	})
	return found
}

func isLoop(node *ast.Node) bool {
	return ast.IsIterationStatement(node, false)
}

func isLoopOrSwitch(node *ast.Node) bool {
	return isLoop(node) || node.Kind == ast.KindSwitchStatement
}

// containsLabeledBreak: a break with the label, outside nested functions.
func containsLabeledBreak(body *ast.Node, label string) bool {
	return unicorn_shared.ContainsNodeSkipping(body, func(child *ast.Node) bool {
		return child.Kind == ast.KindBreakStatement && child.Label() != nil && child.Label().AsIdentifier().Text == label
	}, unicorn_shared.IsFunction)
}

// mayThrow: the block has a point ESLint's code path analysis treats as throwable (a call, construction, member access, reference, or throw).
func mayThrow(c *checker.Checker, block *ast.Node) bool {
	return unicorn_shared.ContainsNodeSkipping(block, func(child *ast.Node) bool {
		switch child.Kind {
		case ast.KindCallExpression, ast.KindNewExpression, ast.KindPropertyAccessExpression, ast.KindElementAccessExpression, ast.KindThrowStatement:
			return true
		case ast.KindIdentifier:
			return isReferenceIdentifier(child) && unicorn_shared.SymbolOfIdentifier(c, child) != nil
		}
		return false
	}, unicorn_shared.IsFunction)
}

// isReferenceIdentifier: an identifier in expression position, not a declared name or a property name.
func isReferenceIdentifier(node *ast.Node) bool {
	parent := node.Parent
	if parent == nil {
		return false
	}
	switch parent.Kind {
	case ast.KindBreakStatement, ast.KindContinueStatement, ast.KindLabeledStatement, ast.KindCatchClause:
		return false
	case ast.KindPropertyAccessExpression, ast.KindVariableDeclaration, ast.KindParameter, ast.KindBindingElement,
		ast.KindFunctionDeclaration, ast.KindClassDeclaration:
		return parent.Name() != node
	}
	return true
}

func exitsList(c *checker.Checker, statements []*ast.Node, breakExits bool) bool {
	for _, statement := range statements {
		if exitsNode(c, statement, breakExits) {
			return true
		}
	}
	return false
}

// isGuardStatement: an if where exactly one branch always exits.
func isGuardStatement(c *checker.Checker, node *ast.Node) bool {
	if node.Kind != ast.KindIfStatement {
		return false
	}
	statement := node.AsIfStatement()
	consequentExits := branchAlwaysExits(c, statement.ThenStatement)
	alternateExits := statement.ElseStatement != nil && branchAlwaysExits(c, statement.ElseStatement)
	return consequentExits != alternateExits
}

func isLetOrConstStatement(node *ast.Node) bool {
	if node.Kind != ast.KindVariableStatement || ast.HasSyntacticModifier(node, ast.ModifierFlagsExport) {
		return false
	}
	flags := node.AsVariableStatement().DeclarationList.Flags
	return flags&(ast.NodeFlagsLet|ast.NodeFlagsConst) != 0 && flags&ast.NodeFlagsUsing == 0 && !ast.HasSyntacticModifier(node, ast.ModifierFlagsAmbient)
}

// isReactHookCall: `useFoo(…)` or `React.useFoo(…)`.
func isReactHookCall(node *ast.Node) bool {
	if node == nil || node.Kind != ast.KindCallExpression {
		return false
	}
	callee := unicorn_shared.Unparen(node.AsCallExpression().Expression)
	if callee.Kind == ast.KindIdentifier {
		return isReactHookName(callee.AsIdentifier().Text)
	}
	if callee.Kind != ast.KindPropertyAccessExpression || callee.QuestionDotToken() != nil {
		return false
	}
	object := callee.Expression()
	name := callee.Name()
	return object.Kind == ast.KindIdentifier && object.AsIdentifier().Text[0] >= 'A' && object.AsIdentifier().Text[0] <= 'Z' &&
		name.Kind == ast.KindIdentifier && isReactHookName(name.AsIdentifier().Text)
}

func isReactHookName(name string) bool {
	return name == "use" || (len(name) > 3 && strings.HasPrefix(name, "use") && (name[3] == '_' || (name[3] >= 'A' && name[3] <= 'Z') || (name[3] >= '0' && name[3] <= '9')))
}

// containsSuspensionPoint: `await`, `yield`, or `for await`, outside nested functions.
func containsSuspensionPoint(node *ast.Node) bool {
	return unicorn_shared.ContainsNodeSkipping(node, func(child *ast.Node) bool {
		return child.Kind == ast.KindAwaitExpression || child.Kind == ast.KindYieldExpression ||
			(child.Kind == ast.KindForOfStatement && child.AsForInOrOfStatement().AwaitModifier != nil)
	}, unicorn_shared.IsFunction)
}

// hasSideEffect approximates eslint-utils' hasSideEffect: calls, construction,
// assignment, update, delete, tagged templates and suspension points.
func hasSideEffect(node *ast.Node) bool {
	return unicorn_shared.ContainsNodeSkipping(node, func(child *ast.Node) bool {
		switch child.Kind {
		case ast.KindCallExpression, ast.KindNewExpression, ast.KindTaggedTemplateExpression,
			ast.KindAwaitExpression, ast.KindYieldExpression, ast.KindDeleteExpression:
			return true
		case ast.KindBinaryExpression:
			return ast.IsAssignmentOperator(child.AsBinaryExpression().OperatorToken.Kind)
		case ast.KindPrefixUnaryExpression:
			operator := child.AsPrefixUnaryExpression().Operator
			return operator == ast.KindPlusPlusToken || operator == ast.KindMinusMinusToken
		case ast.KindPostfixUnaryExpression:
			return true
		}
		return false
	}, unicorn_shared.IsFunction)
}

// isSimpleInitializer: nothing, a literal, or a template without substitutions.
func isSimpleInitializer(node *ast.Node) bool {
	return node == nil || unicorn_shared.IsLiteral(node) || node.Kind == ast.KindNoSubstitutionTemplateLiteral
}

// referencedSymbol is the variable an identifier reads or writes. An export specifier's local name refers to the local binding, not to the export.
func referencedSymbol(c *checker.Checker, node *ast.Node) *ast.Symbol {
	if parent := node.Parent; parent != nil && parent.Kind == ast.KindExportSpecifier {
		local := parent.PropertyName()
		if local == nil {
			local = parent.Name()
		}
		if local == node {
			return c.GetExportSpecifierLocalTargetSymbol(parent)
		}
	}
	return unicorn_shared.SymbolOfIdentifier(c, node)
}

// isVariableSymbol: a binding, not a property or method, so `a.size` and `b.size` do not share a variable.
func isVariableSymbol(symbol *ast.Symbol) bool {
	return symbol != nil && symbol.Flags&(ast.SymbolFlagsVariable|ast.SymbolFlagsFunction|ast.SymbolFlagsClass|ast.SymbolFlagsEnum|ast.SymbolFlagsValueModule|ast.SymbolFlagsAlias) != 0
}

// hasCommonReferencedVariable: the two nodes read a common variable.
func hasCommonReferencedVariable(c *checker.Checker, nodeA *ast.Node, nodeB *ast.Node) bool {
	inB := map[*ast.Symbol]bool{}
	visit := func(node *ast.Node, record func(*ast.Symbol)) {
		unicorn_shared.ContainsNode(node, func(child *ast.Node) bool {
			if child.Kind == ast.KindIdentifier {
				if symbol := referencedSymbol(c, child); isVariableSymbol(symbol) {
					record(symbol)
				}
			}
			return false
		})
	}
	visit(nodeB, func(symbol *ast.Symbol) { inB[symbol] = true })
	found := false
	visit(nodeA, func(symbol *ast.Symbol) {
		if inB[symbol] {
			found = true
		}
	})
	return found
}

func isInFunctionDeclaration(reference *ast.Node, container *ast.Node) bool {
	for ancestor := reference.Parent; ancestor != nil && ancestor != container; ancestor = ancestor.Parent {
		if ancestor.Kind == ast.KindFunctionDeclaration {
			return true
		}
	}
	return false
}

// references lists the identifiers in the container that resolve to symbol, except the declaration name itself.
func references(c *checker.Checker, container *ast.Node, symbol *ast.Symbol, declarationName *ast.Node) []*ast.Node {
	var found []*ast.Node
	var visit func(*ast.Node)
	visit = func(node *ast.Node) {
		if node.Kind == ast.KindIdentifier && node != declarationName && referencedSymbol(c, node) == symbol {
			inTypeQuery := false
			for ancestor := node.Parent; ancestor != nil; ancestor = ancestor.Parent {
				if ancestor.Kind == ast.KindTypeQuery {
					inTypeQuery = true
					break
				}
			}
			if !inTypeQuery {
				found = append(found, node)
			}
		}
		node.ForEachChild(func(child *ast.Node) bool {
			visit(child)
			return false
		})
	}
	visit(container)
	return found
}

type problem struct {
	node  *ast.Node
	fixes []rule.RuleFix
}

// fixFor is getFix with its shouldFix conditions: the guard right after the declaration, a single simple declarator, no comments around.
func fixFor(file *ast.SourceFile, container *ast.Node, declaration *ast.Node, guard *ast.Node, declarationIndex int, guardIndex int, statementCount int) []rule.RuleFix {
	declarationList := declaration.AsVariableStatement().DeclarationList.AsVariableDeclarationList()
	if guardIndex != declarationIndex+1 || len(declarationList.Declarations.Nodes) != 1 {
		return nil
	}
	if !isSimpleInitializer(declarationList.Declarations.Nodes[0].Initializer()) {
		return nil
	}
	declarationRange := unicorn_shared.TrimmedRange(file, declaration)
	guardRange := unicorn_shared.TrimmedRange(file, guard)
	if unicorn_shared.HasCommentInRange(file, declarationRange) {
		return nil
	}
	before := unicorn_shared.Tokens(file, container.Pos(), declarationRange.Pos())
	if len(before) > 0 && before[len(before)-1].IsComment() {
		return nil
	}
	after := unicorn_shared.Tokens(file, guardRange.End(), container.End())
	if len(after) > 0 && after[0].IsComment() {
		return nil
	}
	if unicorn_shared.HasCommentInRange(file, core.NewTextRange(declarationRange.End(), guardRange.Pos())) {
		return nil
	}
	text := file.Text()
	separator := text[declarationRange.End():guardRange.Pos()]
	replacement := unicorn_shared.TrimmedText(file, guard) + separator + unicorn_shared.TrimmedText(file, declaration)
	return []rule.RuleFix{rule.RuleFixReplaceRange(core.NewTextRange(declarationRange.Pos(), guardRange.End()), replacement)}
}

func problemFor(c *checker.Checker, file *ast.SourceFile, container *ast.Node, statements []*ast.Node, declarationIndex int, guardIndex int, declarator *ast.Node) (problem, bool) {
	name := declarator.Name()
	if name == nil || name.Kind != ast.KindIdentifier {
		return problem{}, false
	}
	initializer := declarator.Initializer()
	if isReactHookCall(initializer) {
		return problem{}, false
	}
	if initializer != nil && containsSuspensionPoint(initializer) {
		return problem{}, false
	}
	guard := statements[guardIndex]
	if guardIndex > declarationIndex+1 && !isSimpleInitializer(initializer) {
		return problem{}, false
	}
	if initializer != nil && hasCommonReferencedVariable(c, initializer, guard) &&
		(hasSideEffect(initializer) || hasSideEffect(guard.AsIfStatement().Expression)) {
		return problem{}, false
	}
	symbol := c.GetSymbolAtLocation(name)
	if symbol == nil {
		return problem{}, false
	}
	refs := references(c, container, symbol, name)
	if len(refs) == 0 {
		return problem{}, false
	}
	guardEnd := unicorn_shared.TrimmedRange(file, guard).End()
	for _, ref := range refs {
		if unicorn_shared.TrimmedRange(file, ref).Pos() < guardEnd {
			return problem{}, false
		}
	}
	for _, ref := range refs {
		if !isInFunctionDeclaration(ref, container) {
			continue
		}
		for _, statement := range statements[declarationIndex+1 : guardIndex+1] {
			if unicorn_shared.ContainsNode(statement, func(child *ast.Node) bool {
				return child.Kind == ast.KindCallExpression || child.Kind == ast.KindNewExpression || child.Kind == ast.KindTaggedTemplateExpression
			}) {
				return problem{}, false
			}
		}
		break
	}
	declaration := statements[declarationIndex]
	return problem{node: name, fixes: fixFor(file, container, declaration, guard, declarationIndex, guardIndex, len(statements))}, true
}

func processStatementList(c *checker.Checker, file *ast.SourceFile, container *ast.Node, statements []*ast.Node) []problem {
	var problems []problem
	for declarationIndex, declaration := range statements {
		if declarationIndex > 0 && exitsNode(c, statements[declarationIndex-1], true) {
			break
		}
		if !isLetOrConstStatement(declaration) {
			continue
		}
		// The first guard after the declaration; a statement that always exits makes
		// the ones after it unreachable, which the upstream does not report.
		guardIndex := -1
		for index := declarationIndex + 1; index < len(statements); index++ {
			if isGuardStatement(c, statements[index]) {
				guardIndex = index
				break
			}
			if exitsNode(c, statements[index], true) {
				break
			}
		}
		if guardIndex == -1 {
			continue
		}
		for _, declarator := range declaration.AsVariableStatement().DeclarationList.AsVariableDeclarationList().Declarations.Nodes {
			if p, ok := problemFor(c, file, container, statements, declarationIndex, guardIndex, declarator); ok {
				problems = append(problems, p)
			}
		}
	}
	return problems
}

// isUnreachable: an earlier statement in the block or in an enclosing statement list always exits.
func isUnreachable(c *checker.Checker, node *ast.Node) bool {
	for child := node; child.Parent != nil; child = child.Parent {
		var siblings []*ast.Node
		switch parent := child.Parent; parent.Kind {
		case ast.KindBlock:
			siblings = parent.AsBlock().Statements.Nodes
		case ast.KindSourceFile:
			siblings = parent.AsSourceFile().Statements.Nodes
		case ast.KindCaseClause, ast.KindDefaultClause:
			siblings = parent.Statements()
		default:
			continue
		}
		for _, sibling := range siblings {
			if sibling == child {
				break
			}
			if exitsNode(c, sibling, true) {
				return true
			}
		}
	}
	return false
}

// reportRange is the declared name's range. A name with a type annotation spans the annotation too, as ESTree's loc does.
func reportRange(file *ast.SourceFile, identifier *ast.Node) core.TextRange {
	rng := unicorn_shared.TrimmedRange(file, identifier)
	if parent := identifier.Parent; parent != nil && parent.Kind == ast.KindVariableDeclaration && parent.Name() == identifier && parent.Type() != nil {
		return core.NewTextRange(rng.Pos(), unicorn_shared.TrimmedRange(file, parent.Type()).End())
	}
	return rng
}

// report emits the problems of one statement list, in source order.
func report(ctx rule.RuleContext, problems []problem) {
	sort.SliceStable(problems, func(i, j int) bool {
		return problems[i].node.Pos() < problems[j].node.Pos()
	})
	for _, p := range problems {
		diagnostic := rule.RuleDiagnostic{Range: reportRange(ctx.SourceFile, p.node), Message: rule.RuleMessage{Id: messageID, Description: "Move this declaration after the early exit."}, SourceFile: ctx.SourceFile, RuleName: "unicorn-no-declarations-before-early-exit"}
		if len(p.fixes) > 0 {
			fixes := p.fixes
			diagnostic.FixesPtr = &fixes
		}
		ctx.ReportDiagnostic(diagnostic)
	}
}

// The linter does not run listeners on the source file node itself, so the
// program's statement list is handled from its first top-level statement.
var UnicornNoDeclarationsBeforeEarlyExitRule = rule.Rule{
	Name: "unicorn-no-declarations-before-early-exit",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		file := ctx.SourceFile
		programDone := false
		listeners := rule.RuleListeners{
			ast.KindBlock: func(block *ast.Node) {
				if block.Parent != nil && block.Parent.Kind == ast.KindClassStaticBlockDeclaration {
					return
				}
				if isUnreachable(ctx.TypeChecker, block) {
					return
				}
				report(ctx, processStatementList(ctx.TypeChecker, file, block, block.AsBlock().Statements.Nodes))
			},
		}
		for kind := ast.KindFirstStatement; kind <= ast.KindLastStatement; kind++ {
			listeners[kind] = func(statement *ast.Node) {
				if programDone || statement.Parent == nil || statement.Parent.Kind != ast.KindSourceFile {
					return
				}
				programDone = true
				program := statement.Parent
				report(ctx, processStatementList(ctx.TypeChecker, file, program, program.AsSourceFile().Statements.Nodes))
			}
		}
		return listeners
	},
}
