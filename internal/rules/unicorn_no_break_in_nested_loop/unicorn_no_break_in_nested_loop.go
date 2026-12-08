// Go port of eslint-plugin-unicorn's no-break-in-nested-loop (MIT License, Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)).
// Disallow `break` and optionally `continue` in nested loops and switches inside loops.
package unicorn_no_break_in_nested_loop

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_shared"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const (
	messageID        = "no-break-in-nested-loop"
	switchContinueID = "switch-continue"
)

// UnicornNoBreakInNestedLoopOptions mirrors schema.json.
type UnicornNoBreakInNestedLoopOptions struct {
	CheckContinue bool `json:"checkContinue,omitempty"`
}

func isControlFlow(node *ast.Node) bool {
	return unicorn_shared.IsLoop(node) || node.Kind == ast.KindSwitchStatement
}

// isTarget: a `break` targets the nearest loop or switch, a `continue` the nearest loop.
func isTarget(node *ast.Node, ancestor *ast.Node) bool {
	if node.Kind == ast.KindBreakStatement {
		return isControlFlow(ancestor)
	}
	return unicorn_shared.IsLoop(ancestor)
}

// isNestedControlFlowStatement is true when a loop encloses the statement's
// target, or when the target is a loop with a switch in between it and the statement.
func isNestedControlFlowStatement(node *ast.Node) bool {
	if node.Label() != nil {
		return false
	}
	hasInnerControlFlow := false
	hasTarget := false
	for _, ancestor := range unicorn_shared.Ancestors(node) {
		if unicorn_shared.IsFunction(ancestor) {
			return false
		}
		if hasTarget && unicorn_shared.IsLoop(ancestor) {
			return true
		}
		if hasTarget {
			continue
		}
		if isTarget(node, ancestor) {
			if hasInnerControlFlow && unicorn_shared.IsLoop(ancestor) {
				return true
			}
			hasTarget = true
			continue
		}
		if isControlFlow(ancestor) {
			hasInnerControlFlow = true
		}
	}
	return false
}

// isContinueInSwitchInsideLoop: the nearest loop or switch is a switch.
func isContinueInSwitchInsideLoop(node *ast.Node) bool {
	if node.Kind != ast.KindContinueStatement {
		return false
	}
	for _, ancestor := range unicorn_shared.Ancestors(node) {
		if unicorn_shared.IsLoop(ancestor) {
			return false
		}
		if ancestor.Kind == ast.KindSwitchStatement {
			return true
		}
	}
	return false
}

var UnicornNoBreakInNestedLoopRule = rule.Rule{
	Name: "unicorn-no-break-in-nested-loop",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[UnicornNoBreakInNestedLoopOptions](options, "unicorn-no-break-in-nested-loop")

		check := func(node *ast.Node) {
			if node.Kind == ast.KindContinueStatement && !opts.CheckContinue {
				return
			}
			if !isNestedControlFlowStatement(node) {
				return
			}
			if isContinueInSwitchInsideLoop(node) {
				ctx.ReportNode(node, rule.RuleMessage{Id: switchContinueID, Description: "An unlabeled `continue` inside a `switch` continues the surrounding loop, not the next `case`. Use a labeled `continue` if that is intentional."})
				return
			}
			keyword := "continue"
			if node.Kind == ast.KindBreakStatement {
				keyword = "break"
			}
			ctx.ReportNode(node, rule.RuleMessage{Id: messageID, Description: "Move this nested loop or switch into a function instead of using `" + keyword + "` here."})
		}

		return rule.RuleListeners{
			ast.KindBreakStatement:    check,
			ast.KindContinueStatement: check,
		}
	},
}
