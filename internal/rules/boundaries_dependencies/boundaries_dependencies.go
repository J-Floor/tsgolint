// Port of eslint-plugin-boundaries' dependencies rule (MIT License, Copyright
// (c) 2020 Javier Brea), for the subset J-OS configures. Each import, export,
// require, dynamic import, type import or import-equals in a file of an element
// is checked against the policies in the rule options. The target is resolved
// with the type checker. A relative specifier the checker cannot resolve (such as
// a stylesheet) is classified by its path, and one that names no file is an
// unknown local file, as in the plugin.
package boundaries_dependencies

import (
	"path"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/boundaries_shared"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const ruleName = "boundaries-dependencies"

var BoundariesDependenciesRule = rule.Rule{
	Name: ruleName,
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[boundaries_shared.Options](options, ruleName)
		matcher, err := boundaries_shared.Compile(opts)
		if err != nil {
			panic(ruleName + ": " + err.Error())
		}
		fileName := ctx.SourceFile.FileName()
		from := matcher.DescribeFile(matcher.RelPath(fileName))
		if from.File.IsIgnored || (from.File.IsUnknown && from.Element.IsUnknown) {
			return rule.RuleListeners{}
		}
		// check reports the dependency at node, the plugin's node for it. literal is
		// the string the dependency names, which the checker resolves.
		check := func(node *ast.Node, literal *ast.Node) {
			specifier := literal.Text()
			to := resolveTarget(ctx, matcher, literal, specifier, fileName)
			verdict := matcher.Check(from, to)
			if !verdict.Checked || verdict.Allowed {
				return
			}
			// The message id is the message text, so the text is what J-OS reads and what the tests compare.
			ctx.ReportNode(node, rule.RuleMessage{Id: verdict.Message, Description: verdict.Message})
		}
		return rule.RuleListeners{
			ast.KindImportDeclaration: func(node *ast.Node) {
				if source := node.AsImportDeclaration().ModuleSpecifier; ast.IsStringLiteralLike(source) {
					check(source, source)
				}
			},
			ast.KindExportDeclaration: func(node *ast.Node) {
				if source := node.AsExportDeclaration().ModuleSpecifier; source != nil && ast.IsStringLiteralLike(source) {
					check(source, source)
				}
			},
			ast.KindImportEqualsDeclaration: func(node *ast.Node) {
				reference := node.AsImportEqualsDeclaration().ModuleReference
				if reference == nil || reference.Kind != ast.KindExternalModuleReference {
					return
				}
				if literal := reference.AsExternalModuleReference().Expression; ast.IsStringLiteralLike(literal) {
					check(literal, literal)
				}
			},
			ast.KindImportType: func(node *ast.Node) {
				argument := node.AsImportTypeNode().Argument
				if argument == nil || argument.Kind != ast.KindLiteralType {
					return
				}
				if literal := argument.AsLiteralTypeNode().Literal; literal != nil && ast.IsStringLiteralLike(literal) {
					check(literal, literal)
				}
			},
			ast.KindCallExpression: func(node *ast.Node) {
				call := node.AsCallExpression()
				callee := call.Expression
				isRequire := callee.Kind == ast.KindIdentifier && callee.AsIdentifier().Text == "require"
				if !isRequire && callee.Kind != ast.KindImportKeyword {
					return
				}
				if call.Arguments == nil {
					return
				}
				// The plugin checks every literal argument of the call, and a literal
				// wrapped in an assertion, reporting the argument as written.
				for _, argument := range call.Arguments.Nodes {
					expression := skipParentheses(argument)
					if literal := sourceLiteral(expression); literal != nil {
						check(expression, literal)
					}
				}
			},
		}
	},
}

// skipParentheses returns the expression inside any parentheses. The plugin's AST
// has no parentheses, so a dependency is found through them.
func skipParentheses(node *ast.Node) *ast.Node {
	for node.Kind == ast.KindParenthesizedExpression {
		node = node.AsParenthesizedExpression().Expression
	}
	return node
}

// sourceLiteral returns the string a dependency argument names, looking through
// type assertions (as, satisfies, <T>, !) and parentheses. It returns nil for a
// string known only at runtime.
func sourceLiteral(node *ast.Node) *ast.Node {
	for {
		switch node.Kind {
		case ast.KindAsExpression:
			node = node.AsAsExpression().Expression
		case ast.KindSatisfiesExpression:
			node = node.AsSatisfiesExpression().Expression
		case ast.KindTypeAssertionExpression:
			node = node.AsTypeAssertion().Expression
		case ast.KindNonNullExpression:
			node = node.AsNonNullExpression().Expression
		case ast.KindParenthesizedExpression:
			node = node.AsParenthesizedExpression().Expression
		default:
			if ast.IsStringLiteralLike(node) {
				return node
			}
			return nil
		}
	}
}

// resolveTarget describes the module a literal imports. The checker's resolution
// decides the file. A relative specifier the checker cannot resolve is a file when
// the program sees one at that path (a stylesheet, say). Otherwise, like the
// plugin, it is an unknown local file, and a bare or scoped name is external.
func resolveTarget(ctx rule.RuleContext, matcher *boundaries_shared.Matcher, literal *ast.Node, specifier string, fileName string) boundaries_shared.Entity {
	resolved := ctx.Program.GetResolvedModuleFromModuleSpecifier(ctx.SourceFile, literal)
	if resolved.IsResolved() {
		file := resolved.ResolvedFileName
		inNodeModules := resolved.IsExternalLibraryImport || strings.Contains(file, "/node_modules/")
		origin := boundaries_shared.OriginFor(specifier, inNodeModules)
		if origin != boundaries_shared.OriginLocal {
			return moduleEntity(specifier, origin)
		}
		return describeTarget(matcher, matcher.RelPath(file), specifier)
	}
	if origin := boundaries_shared.OriginUnresolved(specifier); origin != boundaries_shared.OriginLocal {
		return moduleEntity(specifier, origin)
	}
	if strings.HasPrefix(specifier, ".") {
		if target, found := existingRelative(ctx, fileName, specifier); found {
			return describeTarget(matcher, matcher.RelPath(target), specifier)
		}
	}
	return boundaries_shared.UnknownTarget(boundaries_shared.OriginLocal, specifier)
}

// moduleExtensions are the files a relative specifier without an extension may name.
var moduleExtensions = []string{".ts", ".tsx", ".d.ts", ".js", ".jsx", ".mjs", ".cjs", ".mts", ".cts"}

// existingRelative finds the file a relative specifier names on disk, for the
// specifiers the checker does not resolve: the ones it cannot see as module
// specifiers, such as those inside an "as" assertion, and the stylesheets.
// Without a query, the file is looked up as the node resolver does: with each
// extension, then as an index file. A query ("?raw") is stripped first, as the
// bundler does, and the returned path keeps it.
func existingRelative(ctx rule.RuleContext, fileName string, specifier string) (string, bool) {
	target := path.Join(path.Dir(fileName), specifier)
	stripped, _, _ := strings.Cut(target, "?")
	if ctx.Program.FileExists(stripped) {
		return target, true
	}
	candidates := make([]string, 0, 2*len(moduleExtensions)+2)
	for _, extension := range moduleExtensions {
		candidates = append(candidates, stripped+extension)
	}
	if base, ok := strings.CutSuffix(stripped, ".js"); ok {
		candidates = append(candidates, base+".ts", base+".tsx")
	}
	for _, extension := range moduleExtensions {
		candidates = append(candidates, stripped+"/index"+extension)
	}
	for _, candidate := range candidates {
		if ctx.Program.FileExists(candidate) {
			return candidate, true
		}
	}
	return "", false
}

func moduleEntity(specifier string, origin string) boundaries_shared.Entity {
	entity := boundaries_shared.UnknownTarget(origin, specifier)
	entity.Source = boundaries_shared.ModuleSource(specifier)
	return entity
}

func describeTarget(matcher *boundaries_shared.Matcher, relPath string, specifier string) boundaries_shared.Entity {
	entity := matcher.DescribeFile(relPath)
	entity.Specifier = specifier
	return entity
}
