// Sync callbacks, the regular expressions of the upstream rule, and the
// parenthesis lookup of ESLint's function head location.
package solid_reactivity

import (
	"regexp"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_shared"
)

var (
	initialPrefixRegex = regexp.MustCompile(`^(?:initial|default|static[A-Z])`)
	lowerCaseStart     = regexp.MustCompile(`^[a-z]`)
	useOrCreateRegex   = regexp.MustCompile(`^(?:use|create)[A-Z]`)
	syncArrayMethods   = regexp.MustCompile(`^(?:forEach|map|flatMap|reduce|reduceRight|find|findIndex|filter|every|some)$`)
	onKeyRegex         = regexp.MustCompile(`^on[a-z]+$`)
)

// statementSuffix: an ESTree statement type, which ends a stale-capture walk.
func statementSuffix(typ string) bool {
	return strings.HasSuffix(typ, "Statement")
}

// checkForSyncCallbacks marks the functions a call runs synchronously: they
// keep the enclosing scope, so their reads count as the enclosing function's.
func (r *reactivity) checkForSyncCallbacks(node *ast.Node) {
	args := callArguments(node)
	callee := calleeOf(node)
	if len(args) == 1 && isFunctionNode(args[0]) && !isAsyncFunction(args[0]) {
		if callee.Kind == ast.KindIdentifier && r.idx.matchImport(callee, []string{"batch", "produce", "flush"}, callee.Text()) {
			// These Solid APIs take callbacks that run in the current scope.
			r.syncCallbacks[args[0]] = true
		} else if isPlainPropertyAccess(callee) && objectOf(callee).Kind != ast.KindObjectLiteralExpression &&
			syncArrayMethods.MatchString(propertyName(callee)) {
			// Common array methods, or likely array methods, take synchronous callbacks.
			r.syncCallbacks[args[0]] = true
		}
	}
	// Array.from(iterable, mapFn) calls mapFn synchronously (#250).
	if isPlainPropertyAccess(callee) && objectOf(callee).Kind == ast.KindIdentifier &&
		objectOf(callee).Text() == "Array" && propertyName(callee) == "from" &&
		len(args) > 1 && isFunctionNode(args[1]) && !isAsyncFunction(args[1]) {
		r.syncCallbacks[args[1]] = true
	}
	if callee.Kind == ast.KindIdentifier {
		parent := esParent(node)
		if r.idx.matchImport(callee, []string{"createSignal", "createStore", "createOptimistic", "createOptimisticStore"}, callee.Text()) &&
			esType(parent) == "VariableDeclarator" {
			// Allow reactive reads in a state setter when the scope is tracked:
			// const [state, setState] = createStore(...); setState(() => ({ ...state.x }));
			if setter := r.idx.nthDestructuredVariable(parent.Name(), 1); setter != nil {
				for _, ref := range r.idx.refsOf(setter) {
					if ref.read && esType(esParent(ref.identifier)) == "CallExpression" {
						for _, arg := range callArguments(esParent(ref.identifier)) {
							if isFunctionNode(arg) && !isAsyncFunction(arg) {
								r.syncCallbacks[arg] = true
							}
						}
					}
				}
			}
		} else if r.idx.matchImport(callee, []string{"mapArray", "indexArray", "repeat"}, callee.Text()) {
			if len(args) > 1 && isFunctionNode(args[1]) {
				r.syncCallbacks[args[1]] = true
			}
		}
	}
	// IIFEs
	if isFunctionNode(callee) {
		r.syncCallbacks[callee] = true
	}
}

// openParenOfParams is ESLint's getOpeningParenOfParams: the position of the
// `(` that opens a function's parameters, after its type parameters or name.
func (r *reactivity) openParenOfParams(fn *ast.Node) int {
	from := solid_shared.Range(r.file, fn).Pos()
	if tp := fn.TypeParameters(); len(tp) > 0 {
		from = tp[len(tp)-1].End()
	} else if name := fn.Name(); name != nil {
		from = name.End()
	}
	text := r.file.Text()
	for i := from; i < len(text); i++ {
		if text[i] == '(' {
			return i
		}
	}
	return from
}
