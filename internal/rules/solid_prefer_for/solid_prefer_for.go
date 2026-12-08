// Go port of eslint-plugin-solid's prefer-for (MIT License, Copyright (c) 2021 Josh Wilson).
// Enforce using Solid's `<For />` component for mapping an array to JSX elements.
// The Solid version, which ESLint reads from settings.solid.version, comes in
// as the solidVersion option.
package solid_prefer_for

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_shared"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const (
	preferForMessage         = "Use Solid's `<For />` component for efficiently rendering lists. Array#map causes DOM elements to be recreated."
	preferForOrIndexMessage  = "Use Solid's `<For />` component or `<Index />` component for rendering lists. Array#map causes DOM elements to be recreated."
	preferForOrForUnkeyedMsg = "Use Solid's `<For />` component, or `<For keyed={false} />` for index-keyed lists, for rendering lists. Array#map causes DOM elements to be recreated."
)

// SolidPreferForOptions mirrors schema.json.
type SolidPreferForOptions struct {
	// SolidVersion is the targeted Solid major version: 2 has no <Index>.
	SolidVersion SolidVersion `json:"solidVersion,omitempty"`
}

// SolidVersion is a Solid major version, given as a number or as a string
// such as "2.0", which is read by its leading digits as parseInt does.
// Anything else is 0, which is no version.
type SolidVersion int

// UnmarshalJSON implements json.Unmarshaler.
func (v *SolidVersion) UnmarshalJSON(value []byte) error {
	*v = 0
	var number float64
	if err := json.Unmarshal(value, &number); err == nil {
		if number == math.Trunc(number) && number > 0 {
			*v = SolidVersion(number)
		}
		return nil
	}
	var text string
	if err := json.Unmarshal(value, &text); err != nil {
		return err
	}
	digits := text[:len(text)-len(strings.TrimLeft(text, "0123456789"))]
	if major, err := strconv.Atoi(digits); err == nil && major > 0 {
		*v = SolidVersion(major)
	}
	return nil
}

var SolidPreferForRule = rule.Rule{
	Name: "solid-prefer-for",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[SolidPreferForOptions](options, "solid-prefer-for")
		file := ctx.SourceFile

		return rule.RuleListeners{
			ast.KindCallExpression: func(call *ast.Node) {
				// The ESTree parent of a call in `a?.map()` is a ChainExpression,
				// which spans the whole chain; the call itself is that span here.
				chained := inOptionalChain(call)
				container := solid_shared.EsParent(call)
				if container == nil || container.Kind != ast.KindJsxExpression {
					return
				}
				if !solid_shared.IsJsxElement(solid_shared.EsParent(container)) {
					return
				}
				// Parentheses around a chain make ESTree wrap it in a ChainExpression,
				// which is not a MemberExpression callee, so there is no map to find.
				rawCallee := call.AsCallExpression().Expression
				if rawCallee.Kind == ast.KindParenthesizedExpression && inOptionalChain(solid_shared.Unparen(rawCallee)) {
					return
				}
				callee := solid_shared.Unparen(rawCallee)
				if callee == nil || !isMemberNamed(callee, "map") {
					return
				}
				args := call.AsCallExpression().Arguments.Nodes
				if len(args) != 1 {
					return
				}
				mapFn := solid_shared.Unparen(args[0])
				if !isFunction(mapFn) {
					return
				}

				if !hasOnlyPlainParam(mapFn) {
					messageID, message := "preferForOrIndex", preferForOrIndexMessage
					if opts.SolidVersion >= 2 {
						messageID, message = "preferForOrForUnkeyed", preferForOrForUnkeyedMsg
					}
					ctx.ReportNode(call, rule.RuleMessage{Id: messageID, Description: message})
					return
				}

				// The map fn takes no index, so it cannot be an index-keyed list.
				// The fix wraps the array in <For each={...}>, moving the map
				// callback into the children.
				boundary := solid_shared.Range(file, container)
				if chained {
					boundary = solid_shared.Range(file, call)
				}
				array := solid_shared.Range(file, solid_shared.Unparen(memberObject(callee)))
				mapRange := solid_shared.Range(file, mapFn)
				ctx.ReportNodeWithFixes(call, rule.RuleMessage{Id: "preferFor", Description: preferForMessage}, func() []rule.RuleFix {
					return []rule.RuleFix{
						rule.RuleFixReplaceRange(core.NewTextRange(boundary.Pos(), array.Pos()), "<For each={"),
						rule.RuleFixReplaceRange(core.NewTextRange(array.End(), mapRange.Pos()), "}>{"),
						rule.RuleFixReplaceRange(core.NewTextRange(mapRange.End(), boundary.End()), "}</For>"),
					}
				})
			},
		}
	},
}

// inOptionalChain reports whether the call sits in a chain with an optional
// link (`?.`), the case ESTree wraps in a ChainExpression.
func inOptionalChain(call *ast.Node) bool {
	for node := call; node != nil; {
		switch node.Kind {
		case ast.KindCallExpression:
			if node.AsCallExpression().QuestionDotToken != nil {
				return true
			}
			node = node.AsCallExpression().Expression
		case ast.KindPropertyAccessExpression:
			if node.AsPropertyAccessExpression().QuestionDotToken != nil {
				return true
			}
			node = node.AsPropertyAccessExpression().Expression
		case ast.KindElementAccessExpression:
			if node.AsElementAccessExpression().QuestionDotToken != nil {
				return true
			}
			node = node.AsElementAccessExpression().Expression
		case ast.KindNonNullExpression:
			node = node.AsNonNullExpression().Expression
		default:
			return false
		}
	}
	return false
}

// isMemberNamed is getPropertyName(callee) === name: a property access, or an
// element access whose key is a static string, as in `["map"]`, `[`map`]` or
// `["m" + "ap"]`.
func isMemberNamed(node *ast.Node, name string) bool {
	switch node.Kind {
	case ast.KindPropertyAccessExpression:
		return node.AsPropertyAccessExpression().Name().Text() == name
	case ast.KindElementAccessExpression:
		key, ok := solid_shared.StaticString(node.AsElementAccessExpression().ArgumentExpression)
		return ok && key == name
	}
	return false
}

// memberObject is the object of a property or element access.
func memberObject(member *ast.Node) *ast.Node {
	if member.Kind == ast.KindElementAccessExpression {
		return member.AsElementAccessExpression().Expression
	}
	return member.AsPropertyAccessExpression().Expression
}

// isFunction is isFunctionNode: an arrow or a function expression.
func isFunction(node *ast.Node) bool {
	return node != nil && (node.Kind == ast.KindArrowFunction || node.Kind == ast.KindFunctionExpression)
}

// hasOnlyPlainParam is the test for a map callback that cannot read an index:
// one parameter, and not a rest parameter.
func hasOnlyPlainParam(fn *ast.Node) bool {
	params := fn.Parameters()
	if len(params) != 1 {
		return false
	}
	return params[0].AsParameterDeclaration().DotDotDotToken == nil
}
