# `sonar` package contract

Package `sonar`, import path `github.com/typescript-eslint/tsgolint/internal/sonar`.
It is the Go translation of the SonarJS rule helpers (`rules/helpers/*.ts`, master @ 7d097df4)
that the 15 ported rules and the regex / assertion / mocha helpers need. Rule code should not
change it. Anything it does not offer is implemented locally in the rule
package, following the conventions below.

Every Go file starts with the SonarSource licence header and a `// DIVERGENCES:` block.
Read the block of each file a rule relies on. This document is the summary.

```go
import (
    "github.com/microsoft/typescript-go/shim/ast"
    "github.com/microsoft/typescript-go/shim/checker"
    "github.com/microsoft/typescript-go/shim/core"
    "github.com/typescript-eslint/tsgolint/internal/rule"
    "github.com/typescript-eslint/tsgolint/internal/sonar"
)
```

## 1. General conventions

| TS | Go |
|---|---|
| `context: Rule.RuleContext` | `ctx rule.RuleContext`, **by value**, as tsgolint passes it to `Run`. |
| `services: RequiredParserServices` | `ctx rule.RuleContext`. `services.program` is `ctx.Program`, `services.program.getTypeChecker()` is `ctx.TypeChecker`, and `esTreeNodeToTSNodeMap.get(n)` is `n` itself. |
| `isRequiredParserServices(services)` | `sonar.IsRequiredParserServices(ctx)`. It is always true under tsgolint. Keep the check where the TS rule returns `{}`. |
| `estree.Node`, `TSESTree.Node` | `*ast.Node` (typescript-go). |
| `ts.Type`, `ts.Signature`, `ts.Symbol` | `*checker.Type`, `*checker.Signature`, `*ast.Symbol`. |
| `undefined` / `null` result | `nil`. For a `string \| null` result, use `(string, bool)`. |
| `Scope.Variable`, `Scope.Scope`, `Scope.Reference`, `Scope.Definition` | `*sonar.Variable`, `*sonar.Scope`, `*sonar.Reference`, `*sonar.Definition` (section 4). |
| Exported names | PascalCase of the TS name, e.g. `getTypeFromTreeNode` becomes `GetTypeFromTreeNode`. |

### Parentheses: the one rule to remember

ESTree has no `ParenthesizedExpression`. typescript-go keeps it. The package applies this rule everywhere:

- **Kind predicates (`Is*`) test exactly the node you pass.** `IsIdentifier((x))` is false. When the TS code reads a child (`node.callee`, `node.arguments[i]`, `node.init`, `node.left`, `node.object`, ...), get it through the accessors below or through `sonar.Unparen(...)`. Then pass it to a predicate or compare it by identity.
- **Resolvers and navigators (`Get*`, `Resolve*`, the accessors) skip parentheses on their input and never return a `ParenthesizedExpression`.** Every `Reference.WriteExpr` and every `Scope.Block` is unparenthesised too.
- **Identity comparisons** (`getUniqueWriteReference(v) === definition.node.init`) must compare unparenthesised nodes on both sides. Use `sonar.Init(decl)`, not `decl.Initializer()`.

ESTree accessors that implement this rule (file `estree.go`):

| ESTree | Go |
|---|---|
| `call.callee` / `newExpr.callee` | `sonar.Callee(call)` |
| `member.object` | `sonar.MemberObject(member)` |
| `member.property` | `sonar.MemberProperty(member)`: the name of a `PropertyAccessExpression` (an `Identifier`, or a `PrivateIdentifier` for `a.#b`), or the unparenthesised argument of an `ElementAccessExpression` |
| `member.computed` | `sonar.IsComputedMember(member)` |
| `member.optional` / `call.optional` | `sonar.IsOptional(n)` (this link is written with `?.`) |
| `declarator.init` | `sonar.Init(variableDeclaration)` |
| `node.parent` (and the last of `getAncestors`) | `sonar.GetParent(ctx, node)` = `sonar.ESTreeParent(node)`, which skips parentheses |
| `n.type === 'ChainExpression'` parent, or a child slot holding a `ChainExpression` | `sonar.HasChainExpressionParent(n)` on the unparenthesised node (see the `ChainExpression` row in section 2) |
| strip parentheses | `sonar.Unparen(n)`, which is nil-safe |
| ESTree `typeAnnotation` of a declaration / parameter / return type | `sonar.ESTreeTypeAnnotation(decl.Type)`: nil for a JSDoc type that typescript-go reparsed into `Type` in a JS file (`NodeFlagsReparsed`; it lies in the comment, before the name). Never extend a range to, or test the kind of, a raw `.Type` |

## 2. ESTree to typescript-go mapping table

| ESTree (`node.type`) | typescript-go (`node.Kind`) and notes |
|---|---|
| `Program` | `ast.KindSourceFile` (`ctx.SourceFile.AsNode()`). `program.body` is `ctx.SourceFile.Statements.Nodes`. |
| `Identifier` | `KindIdentifier` (`n.Text()`). Declaration names, property names and JSX tag names are `Identifier` too; in ESTree a JSX tag name is a `JSXIdentifier`. `PrivateIdentifier` is `KindPrivateIdentifier`. |
| `Literal` (string) | `KindStringLiteral` (`n.Text()` is the cooked value). `sonar.IsStringLiteral`. |
| `Literal` (number / bigint) | `KindNumericLiteral` / `KindBigIntLiteral`. |
| `Literal` (regex) | `KindRegularExpressionLiteral`. `n.Text()` is `/pattern/flags`. Use `sonar.IsRegexLiteral` (the TS `instanceof RegExp`). |
| `Literal` (`true`, `false`, `null`) | `KindTrueKeyword`, `KindFalseKeyword`, `KindNullKeyword`. `sonar.IsLiteral` covers every Literal kind. |
| `TemplateLiteral` | `KindNoSubstitutionTemplateLiteral` (no `${}`, i.e. `sonar.IsStaticTemplateLiteral`) or `KindTemplateExpression` (head plus spans). `sonar.IsTemplateLiteral`. |
| `TaggedTemplateExpression` | `KindTaggedTemplateExpression`: `.Tag`, `.Template`. |
| `MemberExpression` (`a.b`) | `KindPropertyAccessExpression`, not computed. |
| `MemberExpression` (`a[b]`) | `KindElementAccessExpression`, computed. Use `sonar.IsMemberExpression`, `MemberObject`, `MemberProperty`. |
| `ChainExpression` | **No node.** Each link carries `NodeFlagsOptionalChain` (`ast.IsOptionalChain`). A link written with `?.` has a `QuestionDotToken` (`sonar.IsOptional`). ESTree wraps the *maximal* chain in one `ChainExpression`: `sonar.HasChainExpressionParent(n)` is true only for an optional-chain link whose parent does not continue the chain with `n` as its expression. So `a?.b.c` inside `a?.b.c?.d` is **not** a match (unlike `ast.IsOutermostOptionalChain`, which restarts at every `?.`), while `a?.b` in `(a?.b).c` or `(a?.b)(x)` is (parentheses end a chain in both ASTs). Where the TS tests `.type === 'MemberExpression' \| 'CallExpression'` on a child slot (callee, object, argument, init, return argument, ...), add `!sonar.HasChainExpressionParent(sonar.Unparen(slot))`. |
| `CallExpression` / `NewExpression` | `KindCallExpression` / `KindNewExpression`. Arguments are `n.Arguments()`, which is nil for `new X`. |
| `ImportExpression` (`import('x')`) | `KindCallExpression` whose `Expression().Kind == KindImportKeyword`. |
| `BinaryExpression` | `KindBinaryExpression` (`AsBinaryExpression().Left / OperatorToken.Kind / Right`) when it is neither logical, assignment nor comma: `sonar.IsESTreeBinaryExpression`. |
| `LogicalExpression` | `KindBinaryExpression` with `&&`, `\|\|`, `??`: `sonar.IsLogicalExpression`. |
| `AssignmentExpression` | `KindBinaryExpression` with `=`, compound or logical assignment: `sonar.IsAssignmentExpression` (`ast.IsAssignmentOperator`). |
| `SequenceExpression` | `KindBinaryExpression` with `KindCommaToken`, nested left-associatively: `sonar.IsSequenceExpression`. |
| `UnaryExpression` / `UpdateExpression` | `KindPrefixUnaryExpression` (`!`, `-`, `+`, `~`, `++x`, `--x`), `KindPostfixUnaryExpression` (`x++`), `KindTypeOfExpression`, `KindVoidExpression`, `KindDeleteExpression`. |
| `AwaitExpression`, `YieldExpression`, `ConditionalExpression`, `SpreadElement` | Same name with `Kind` prefix. |
| `ThisExpression` / `Super` | `KindThisKeyword` / `KindSuperKeyword`. |
| `ArrayExpression` | `KindArrayLiteralExpression` that is **not** a destructuring target: `sonar.IsArrayExpression`. |
| `ObjectExpression` | `KindObjectLiteralExpression` that is not a destructuring target: `!sonar.IsDestructuringPattern(n)`. |
| `Property` | `KindPropertyAssignment` (`a: v`), `KindShorthandPropertyAssignment` (`{a}`), `KindMethodDeclaration` (`m() {}`, ESTree `method: true` whose value is a FunctionExpression), `KindGetAccessor` / `KindSetAccessor` (`kind: 'get'/'set'`). `SpreadElement` in an object literal is `KindSpreadAssignment`. A computed key is `KindComputedPropertyName`; its ESTree `key` is `.Expression`. |
| `ObjectPattern` / `ArrayPattern` (declaration or parameter) | `KindObjectBindingPattern` / `KindArrayBindingPattern`. Elements are `KindBindingElement` (`PropertyName()` = key, `Name()` = value, `Initializer` = default, `DotDotDotToken` = rest), or `KindOmittedExpression` for a hole. |
| `ObjectPattern` / `ArrayPattern` (assignment) | `KindObjectLiteralExpression` / `KindArrayLiteralExpression` on the left of `=`, in a for-in/of initialiser, or nested: `sonar.IsDestructuringPattern`. A default `[a = 1]` is a `BinaryExpression` `=` element. A rest is `KindSpreadElement` / `KindSpreadAssignment`. A shorthand default `{a = 1}` is `ShorthandPropertyAssignment.ObjectAssignmentInitializer`. |
| `AssignmentPattern`, `RestElement` | No node: an `Initializer` / `DotDotDotToken` on the parameter or binding element, or the assignment forms above. |
| `VariableDeclaration` | `KindVariableDeclarationList` (`Declarations.Nodes`). The kind is in the flags: `NodeFlagsLet`, `NodeFlagsConst`, `NodeFlagsUsing`, `NodeFlagsAwaitUsing`, otherwise `var`. As a statement it is wrapped in `KindVariableStatement`; in `for` heads it is the bare list. |
| `VariableDeclarator` | `KindVariableDeclaration`: `Name()` = id, `sonar.Init(n)` = init. |
| `FunctionDeclaration` | `KindFunctionDeclaration` **with** a body. Without a body it is `TSDeclareFunction` (overload or `declare`). |
| `FunctionExpression` | `KindFunctionExpression`, **and** `KindMethodDeclaration` / `KindGetAccessor` / `KindSetAccessor` / `KindConstructor` with a body. That TS node plays both the ESTree `MethodDefinition`/`Property` role (key, decorators, `static`) and the role of its value `FunctionExpression` (params, body, scope). |
| `ArrowFunctionExpression` | `KindArrowFunction`. `Body()` is a `Block` or an expression. The `=>` token is `AsArrowFunction().EqualsGreaterThanToken`. |
| `MethodDefinition` | `KindMethodDeclaration`, `KindGetAccessor`, `KindSetAccessor`, `KindConstructor` in a class. Abstract ones are `TSAbstractMethodDefinition`. |
| `PropertyDefinition` / `TSPropertySignature` | `KindPropertyDeclaration` (class) / `KindPropertySignature` (interface or type literal). |
| `ClassDeclaration` / `ClassExpression` / `ClassBody` | `KindClassDeclaration` / `KindClassExpression`. There is no body node: `ClassLikeData().Members`. `superClass` is the `extends` `HeritageClause`'s `ExpressionWithTypeArguments.Expression`. |
| `StaticBlock` | `KindClassStaticBlockDeclaration` (`.Body` is a `Block`). |
| `BlockStatement` | `KindBlock`. Function bodies are `Block`s too. |
| `SwitchStatement` / `SwitchCase` | `KindSwitchStatement` with `CaseBlock` (`KindCaseBlock`) and then `KindCaseClause` / `KindDefaultClause`. |
| `CatchClause` | `KindCatchClause`. The param is `.VariableDeclaration.Name()`; the body is `.Block`. |
| `ForInStatement` / `ForOfStatement` | `KindForInStatement` / `KindForOfStatement` (`AsForInOrOfStatement()`: `Initializer`, `Expression`, `Statement`, `AwaitModifier`). |
| `ExpressionStatement`, `IfStatement`, `ReturnStatement`, `ThrowStatement`, `WhileStatement`, ... | Same name with `Kind` prefix. Directives (`'use strict'`) are plain `ExpressionStatement`s with a `StringLiteral`. |
| `ImportDeclaration` | `KindImportDeclaration`: `.ModuleSpecifier` (= `source`) and `.ImportClause`. `importKind === 'type'` is `ImportClause.IsTypeOnly()`; `sonar.IsTypeOnlyImport`. |
| `ImportDefaultSpecifier` | `KindImportClause` (its `Name()`). |
| `ImportNamespaceSpecifier` | `KindNamespaceImport`. |
| `ImportSpecifier` | `KindImportSpecifier`: `PropertyName()` = imported if renamed, `Name()` = local, `IsTypeOnly()` = `importKind === 'type'`. |
| `TSImportEqualsDeclaration` | `KindImportEqualsDeclaration` (`.ModuleReference` is a `KindExternalModuleReference` or an entity name). |
| `ExportNamedDeclaration`, `ExportDefaultDeclaration`, `ExportAllDeclaration` | Modifiers on the declaration (`export`, `default`), `KindExportDeclaration` (`export {a}` / `export * from`), `KindExportAssignment` (`export default expr` / `export =`). |
| `TSAsExpression`, `TSNonNullExpression`, `TSSatisfiesExpression`, `TSTypeAssertion` | `KindAsExpression`, `KindNonNullExpression`, `KindSatisfiesExpression`, `KindTypeAssertionExpression`. These are kept in both trees. |
| `TSUnionType`, `TSTypeReference`, `TSIndexedAccessType`, ... | `KindUnionType`, `KindTypeReference`, `KindIndexedAccessType`, ... typescript-estree drops `ParenthesizedType` (`ast.SkipTypeParentheses`). |
| `TSQualifiedName` | `KindQualifiedName` (`Left`, `Right`). |
| `TSModuleDeclaration`, `TSEnumDeclaration`, `TSInterfaceDeclaration`, `TSTypeAliasDeclaration` | `KindModuleDeclaration`, `KindEnumDeclaration`, `KindInterfaceDeclaration`, `KindTypeAliasDeclaration`. |
| `JSXElement`, `JSXOpeningElement`, `JSXAttribute`, `JSXExpressionContainer`, `JSXText`, `JSXFragment` | `KindJsxElement` or `KindJsxSelfClosingElement`, `KindJsxOpeningElement`, `KindJsxAttribute`, `KindJsxExpression`, `KindJsxText`, `KindJsxFragment`. A tag name is an `Identifier`, a `PropertyAccessExpression` (ESTree `JSXMemberExpression`), `KindThisKeyword` or `KindJsxNamespacedName`. **A `PropertyAccessExpression` or `Identifier` listener therefore also fires on JSX tag names**: filter with `ast.IsJsxTagName(n)` where ESTree would not match. |
| `node.loc`, `node.range` | `utils.TrimNodeTextRange(file, n)` (UTF-8 byte offsets; `n.Pos()` includes leading trivia). Convert with `sonar.GetLineAndColumn` (section 6). |
| `sourceCode.getText(n)` | `scanner.GetSourceTextOfNodeFromSourceFile(ctx.SourceFile, n, false)`, or slice `ctx.SourceFile.Text()` with the trimmed range. |
| `sourceCode.getTokenBefore/After`, `getFirstToken` | Not provided. Use `scanner.GetScannerForSourceFile(file, pos)` (`Scan`, `Token`, `TokenStart`, `TokenEnd`), as `location.go` does. It does not rescan regex, template or JSX tokens. |
| `sourceCode.visitorKeys` + `childrenOf` | `sonar.ChildrenOf(n)`: typescript-go children minus punctuation, modifier and syntax keyword tokens. |

### `node.parent` differences

TS parent chains contain nodes that ESTree lacks:

- `ParenthesizedExpression`, which `GetParent` / `ESTreeParent` skip.
- `VariableDeclarationList` and `VariableStatement` above a `VariableDeclaration`.
- `CaseBlock` between `SwitchStatement` and its clauses.
- `HeritageClause` and `ExpressionWithTypeArguments` around `superClass`.
- `ComputedPropertyName` around a computed key.
- `TemplateSpan`.
- `ImportClause` / `NamedImports` between `ImportDeclaration` and its specifiers.
- `NamedExports`.
- `JsxAttributes`.

Two ESTree constructs have no TS node: `ChainExpression` and the `FunctionExpression` child of a method. Write parent tests against TS kinds. Use `FindFirstMatchingLocalAncestor` with predicates on TS kinds.

## 3. ESLint listeners and selectors in tsgolint

`Run(ctx rule.RuleContext, options any) rule.RuleListeners` returns `map[ast.Kind]func(*ast.Node)`, with **one function per kind**. Merge several ESTree selectors that map to the same kind into one function, in the order the TS rule declares them.

| ESLint | tsgolint |
|---|---|
| `Foo` | `ast.KindFoo` (see the mapping table; one ESTree type may need several kinds, e.g. `MemberExpression` needs `KindPropertyAccessExpression` and `KindElementAccessExpression`). |
| `'Foo:exit'` | `rule.ListenerOnExit(ast.KindFoo)` |
| `Program` (enter) | Code at the start of `Run` (no `SourceFile` listener fires). |
| `'Program:exit'` | `ast.KindEndOfFile`. The linter visits `SourceFile.EndOfFileToken` last, after every statement. `rule.ListenerOnExit(ast.KindEndOfFile)` also works. |
| `':function'` / `':function:exit'` | Register the same function on `KindFunctionDeclaration`, `KindFunctionExpression`, `KindArrowFunction`, `KindMethodDeclaration`, `KindGetAccessor`, `KindSetAccessor`, `KindConstructor`, plus their `ListenerOnExit`. Guard with `sonar.IsFunctionNode(n)` so bodiless declarations are skipped. |
| `'Literal[regex]'` | `KindRegularExpressionLiteral` plus `sonar.IsRegexLiteral(n)`. |
| `'BinaryExpression[operator="in"]'` | `KindBinaryExpression` and `OperatorToken.Kind == ast.KindInKeyword`. |
| `'VariableDeclarator[init.type="CallExpression"]'` | `KindVariableDeclaration` and `sonar.Init(n) != nil && sonar.Init(n).Kind == ast.KindCallExpression`. |
| `CallExpression[callee.property.name="x"]` | `KindCallExpression` and `sonar.IsMemberWithProperty(sonar.Callee(n), "x")` (both dot and computed `a[x]`). |
| `AssignmentExpression` | `KindBinaryExpression` and `sonar.IsAssignmentExpression(n)`. |
| `'PropertyDefinition, TSPropertySignature'` | `KindPropertyDeclaration` and `KindPropertySignature`. |
| `ObjectExpression` / `ArrayExpression` only | `rule.ListenerOnNotAllowPattern(ast.KindObjectLiteralExpression / KindArrayLiteralExpression)`, plus `ListenerOnExit` of that kind for `:exit`. The plain `Kind...` listener fires for patterns too. |
| `ObjectPattern` / `ArrayPattern` | `KindObjectBindingPattern` / `KindArrayBindingPattern` **and** `rule.ListenerOnAllowPattern(ast.KindObjectLiteralExpression / KindArrayLiteralExpression)` (assignment targets). |
| Ancestry selectors (`A > B`, `A B`) | Listen on `B` and test `sonar.GetParent` or the ancestors in code. |

The traversal is depth-first in source order. Enter listeners fire before children and exit listeners after them, as in ESLint. The left side of `=` is visited before its right side.

## 4. Scope analysis model (replaces `context.sourceCode.getScope` and friends)

The model is built lazily per file by walking the typescript-go AST once (`scope_builder.go`). It reproduces eslint-scope as extended by typescript-eslint: scope nesting, `Definition`s, `Reference`s with read/write flags, `writeExpr`, `init`, `partial`, and the close-time resolution order. As a result, `Variable.References` is ordered as in ESLint. **Names resolve by scope lookup, as in ESLint, not through checker symbols.** The checker is used only for builtin globals.

```go
type ScopeManager struct { Scopes []*Scope /* creation order; [0] = global */; GlobalScope *Scope }
func (m *ScopeManager) Acquire(node *ast.Node, inner bool) *Scope   // scopeManager.acquire(node, inner)
func (m *ScopeManager) GetScope(node *ast.Node) *Scope              // sourceCode.getScope(node)
func GetScopeManager(ctx rule.RuleContext) *ScopeManager            // sourceCode.scopeManager
func GetScope(ctx rule.RuleContext, node *ast.Node) *Scope          // sourceCode.getScope(node)

type Scope struct {
    Type ScopeType; Block *ast.Node; Upper *Scope; ChildScopes []*Scope
    Variables []*Variable; References []*Reference; Through []*Reference
    VariableScope *Scope; FunctionExpressionScope bool; IsStrict bool
}
func (s *Scope) FindVariable(name string) *Variable // scope.variables.find(v => v.name === name) / scope.set.get(name)

type Variable struct {
    Name string; Identifiers []*ast.Node; References []*Reference; Defs []*Definition
    Scope *Scope; Writeable *bool // nil = undefined; &false = builtin global
}
type Reference struct {
    Identifier *ast.Node; From *Scope; Resolved *Variable
    WriteExpr *ast.Node; Init bool; Partial bool
}
func (r *Reference) IsWrite() / IsRead() / IsWriteOnly() / IsReadOnly() / IsReadWrite() bool

type Definition struct {
    Type DefinitionType; Name *ast.Node; Node *ast.Node; Parent *ast.Node
    Kind string // "var"|"let"|"const"|"using"|"await using", Variable defs only
    Rest bool   // Parameter defs only
}
```

`ScopeType` constants (the ESLint strings): `ScopeTypeGlobal`, `Module`, `Function`, `FunctionExpressionName`, `Block`, `Switch`, `Catch`, `With`, `For`, `Class`, `ClassFieldInitializer`, `ClassStaticBlock`, `TSModule`, `TSEnum`.
`DefinitionType` constants: `DefinitionTypeCatchClause`, `ClassName`, `FunctionName`, `ImplicitGlobalVariable` (never produced), `ImportBinding`, `Parameter`, `Variable`, `TSEnumName`, `TSEnumMember`, `TSModuleName`, `Type`.

**Scopes and their `Block` node:**

| Scope | Block node |
|---|---|
| global and module | `SourceFile` (the module scope is always present; files are treated as ES modules) |
| function | `FunctionDeclaration`, `FunctionExpression`, `ArrowFunction`, `MethodDeclaration`, `GetAccessor`, `SetAccessor`, `Constructor`. Every one except arrows has an implicit `arguments` variable. |
| function-expression-name | a named `FunctionExpression` |
| block | `Block`, except function and static-block bodies |
| switch | `SwitchStatement` |
| catch | `CatchClause` |
| with | `WithStatement` |
| for | `ForStatement`, `ForInStatement` or `ForOfStatement` whose head is a non-`var` declaration list |
| class | `ClassDeclaration`, `ClassExpression` |
| class-field-initializer | the unparenthesised initializer of a `PropertyDeclaration` |
| class-static-block | `ClassStaticBlockDeclaration` |
| tsModule | `ModuleDeclaration` |
| tsEnum | `EnumDeclaration` |

`GetScope(SourceFile)` returns the global scope; any other node gets the innermost scope. A method's name, computed key and decorators resolve to the enclosing scope, as with the ESTree `MethodDefinition`.

**What each `Definition` field holds** (ESTree name → TS node):

- **Variable:** `Node` = `VariableDeclaration` (ESTree declarator), `Parent` = `VariableDeclarationList`. Use `sonar.Init(def.Node)` for `def.node.init`.
- **Parameter:** `Node` = the function-like node.
- **FunctionName:** `Node` = `FunctionDeclaration` (also bodiless) or the named `FunctionExpression`.
- **ClassName:** `Node` = `ClassDeclaration` or `ClassExpression`.
- **CatchClause:** `Name` = the whole catch parameter.
- **ImportBinding:**
  - `Node` = `ImportSpecifier`, `ImportClause` (default import), `NamespaceImport` or `ImportEqualsDeclaration`.
  - `Parent` = `ImportDeclaration` or `ImportEqualsDeclaration`.
  - `importKind` is `Node.IsTypeOnly()` for specifiers and `sonar.IsTypeOnlyImport(Parent)` for declarations.
- **TSEnumName / TSEnumMember / TSModuleName / Type:** `Node` = the declaration.

**Write references** follow eslint-scope exactly:

| Source | References created |
|---|---|
| `const x = e` | write, `WriteExpr = e`, `Init`. Without an initializer, no reference. |
| `const {a} = obj` | write to `a`, `WriteExpr = obj` (the **whole** right-hand side), `Partial`, `Init`. |
| `const {a = d} = obj` | two writes, `d` and then `obj`, so `GetUniqueWriteReference` returns nil. |
| parameter `p = d` | write `d`, `Init`. A parameter without a default has no write. |
| `x = e`, `[a] = e`, `({a} = e)` | write, `WriteExpr = e`, `Init` false. |
| `x += e` (also `&&=`, `||=`, `??=`) | read-write, `WriteExpr = e`. |
| `x++` | read-write, `WriteExpr` nil. |
| `for (const x of e)` | write `e`, `Partial`, `Init`. |
| `for (x of e)` | write `e`, `Partial`. |

Imports, function and class names, catch parameters and plain parameters have definitions but no write. Shorthand `{a}` in an object literal is a read of `a`. `export {a}` is a read of `a`.

**Globals.** ESLint's configured globals and typescript-eslint's lib variables become **builtin globals**. A builtin global is a name not declared in the file that the checker resolves (value meaning) to declarations that all sit in other `.d.ts` files (lib, `@types/*`), or to no declaration (`undefined`, `globalThis`). It lives in `GlobalScope`, has no `Defs` and has `Writeable == &false`, which drives the FQN builtin branch. Builtins are created lazily on lookup. A name the checker does not know (e.g. `describe` without `@types/mocha`) stays unresolved: it goes to `Through` and `GetVariableFromName` returns nil.

**References are value references only.** Type positions create none, except `typeof x` in a type, as typescript-eslint does. JSX component tags (`<Foo>`, `<Foo.Bar>`) are read references to the root identifier. `Reference.Identifier` is always a `KindIdentifier` node. Its `.Parent` is the TS parent, so apply the section-2 parent differences.

**Lifetime and caching (`cache.go`).**

- What is cached per `(ctx.Program, ctx.TypeChecker, ctx.SourceFile)`: the scope manager, the file-import set and the dependency set.
- When a slot is rebuilt: as soon as that checker moves to another file. tsgolint gives a checker to one worker at a time and runs all rules of a file before the next file.
- When a slot is dropped: when its program is garbage-collected (weak keys plus `runtime.AddCleanup`). Programs linted at the same time keep separate slots. Nothing in a slot holds a strong pointer to its program or checker.
- What callers can do: build per-rule caches keyed by `*sonar.Variable` or `*ast.Node` inside `Run` (they live for one file).
- What callers must not do: keep `*sonar.Scope` or `*sonar.Variable` values across files.

## 5. Reporting and secondary locations

```go
type ReportDescriptor struct {
    Node *ast.Node; Loc *core.TextRange // Loc wins over Node (ESLint)
    Message rule.RuleMessage            // Id + final Description
    Fixes func() []rule.RuleFix; Suggestions func() []rule.RuleSuggestion // Fixes first, then Suggestions
}
type IssueLocation struct { Range core.TextRange; Message string } // Message "" = undefined
func Report(ctx rule.RuleContext, d ReportDescriptor, secondaryLocations []IssueLocation)
func ToSecondaryLocation(file *ast.SourceFile, startLoc *ast.Node, message string) IssueLocation
func ToSecondaryLocationSpan(file *ast.SourceFile, startLoc, endLoc *ast.Node, message string) IssueLocation
func ToSecondaryLocationRange(r core.TextRange, message string) IssueLocation
func ExpandMessage(message string, data ...MessageData) string // {{key}} substitution, data order
```

- **The primary range** is `utils.TrimNodeTextRange(ctx.SourceFile, node)`. It skips leading trivia, as tsgolint's `ReportNode` does. For tokens, compute a range with the scanner and set `Loc`.
- **Secondary locations** become tsgolint **labeled ranges** (`rule.RuleDiagnostic.LabeledRanges`, label = message, possibly `""`). Headless output carries them as `labeled_ranges`; the rule tester renders them in snapshots. There is no sonar-runtime JSON encoding and no `cost`.
- **Plain ESLint reports** without secondaries can call `ctx.ReportNode` directly or `sonar.Report(ctx, d, nil)`.
- **Messages:** `generate-meta.ts` is not ported. Each rule defines its own `rule.RuleMessage` builders (`Id` = the ESLint `messageId`, or a short rule-local id when the TS uses a raw `message`; `Description` = the expanded text). `meta.ts` / `generated-meta.js` have no Go counterpart, and `hasSecondaries` / `sonarRuntime` are moot.
- **Registration:** the fork registers rules in its own `cmd/tsgolint/*_rules.go` `init()` that appends to `allRules`, as `jos_rules.go` does. That is outside this package.
- **`getMainFunctionTokenLocation(fn, parent, ctx)`** becomes `sonar.GetMainFunctionTokenLocation(ctx.SourceFile, fn, sonar.GetParent(ctx, fn))`. It returns a `core.TextRange`; `Pos() < 0` (`core.UndefinedTextRange()`) means TS undefined.

## 6. Offsets, lines, columns

- tsgolint ranges and Go string indexes are **UTF-8 byte offsets**. JavaScript string indexes (`.length`, regexpp `start`/`end`, `range` arithmetic on a string value) are **UTF-16 code units**.
  - Use `sonar.UTF16Length(s)`, `sonar.UTF16IndexToByteOffset(s, i)` and `sonar.ByteOffsetToUTF16Index(s, b)`.
  - Regex helpers that map a pattern index (UTF-16, in the literal's value) to a source position must convert explicitly. Remember that a string literal's value differs from its raw source because of escapes.
- `sonar.GetLineAndColumn(file, pos)` returns ESLint's `loc` convention: a 1-based line and a 0-based UTF-16 column. Use it where a rule compares `loc.start.line` values.
- `StringLiteral.Text()` is the cooked value. The raw text, with quotes, is the source slice of the trimmed range. `GetSimpleRawStringValue` returns a template's raw text without CRLF normalisation, like typescript-estree.

## 7. Ordering and determinism

- Never iterate a Go map where TS iterates a `Map`, `Set`, object keys or an array in insertion order. Keep a slice next to the map, as `DependencySet.Names()` and `Scope.Variables` do.
- All package outputs are ordered. `Scopes` is in creation order (= ESLint). `Variables` is in declaration order. `References` and `Through` are in ESLint order. `ChildrenOf` follows `ForEachChild` (source order). `TypeOrigin` members are in source order.
- Maps inside this package are used only for membership or lookup, except `cache.go`'s pruning loop, whose order does not matter.

## 8. Go regular expressions

RE2 has no lookaround and no backreferences, and `\s`, `\w`, `\b` are ASCII-only. JS `\s` also matches U+00A0, U+FEFF, U+2028/2029 and the other Unicode spaces (`utils.IsStrWhiteSpace` implements the JS set).

The ported helpers use no regular expression, so no rewrite was needed here. Rule code rewrites by hand any rule regex that relies on lookaround, backreferences or Unicode `\s` / `\w` / `\b`, and lists it in the file's DIVERGENCES. Regexes **analysed** by S5860/S6328 (user code) cannot be compiled with Go `regexp` either; they use the JS-regex parser in `sonar/regex` (a regexpp port).

## 9. Exported symbol index

| Go signature | Replaces (TS) |
|---|---|
| **ast.go** | |
| `type FunctionNodeType = *ast.Node` | `FunctionNodeType` |
| `func IsFunctionNode(node *ast.Node) bool` | `isFunctionNode`, `FUNCTION_NODES.includes(n.type)` |
| `func IsIdentifier(node *ast.Node, values ...string) bool` | `isIdentifier` |
| `func IsTypeOnlyImport(node *ast.Node) bool` | `isTypeOnlyImport` (ImportDeclaration or ImportEqualsDeclaration) |
| `func IsIfStatement(node *ast.Node) bool` | `isIfStatement` |
| `func IsMemberWithProperty(node *ast.Node, values ...string) bool` | `isMemberWithProperty` |
| `func IsMemberExpressionOf(node *ast.Node, objectValue string, propertyValue ...string) bool` | `isMemberExpression(node, obj, ...props)`; false for a member wrapped in a `ChainExpression` (`sonar.IsMemberExpression` is the ESTree type test) |
| `func UnwrapTypeScriptExpression(node *ast.Node) *ast.Node` | `unwrapTypeScriptExpression`; also skips parentheses |
| `func IsStaticMethodCall(node *ast.Node, objectName string, methodName string) bool` | `isStaticMethodCall`; false for a `ChainExpression` callee such as `(a?.b)(x)` |
| `func GetProperty(ctx rule.RuleContext, expr *ast.Node, key string) (property *ast.Node, found bool)` | `getProperty(expr, key, ctx)`: Property = (node,true); TS null = (nil,true); TS undefined (unresolved spread) = (nil,false). Property = PropertyAssignment, ShorthandPropertyAssignment, method/get/set of an object literal. `computed` is not checked (as in TS) |
| `func GetPropertyWithValue(ctx rule.RuleContext, objectExpression *ast.Node, propertyName string, propertyValue any) *ast.Node` | `getPropertyWithValue`; value is string, bool, float64, int or nil (= null literal); nil result = TS undefined |
| `func PropertyValue(property *ast.Node) *ast.Node` | Go-only: ESTree `Property.value` (initializer / shorthand name / the method itself) |
| `func GetReturnedExpression(factory *ast.Node) *ast.Node` | `getReturnedExpression`; nil = undefined |
| `func GetStaticExpressionValue(expression *ast.Node) (string, bool)` | `getStaticExpressionValue`; ok=false = undefined |
| `func CookTemplateLiteral(node *ast.Node) (string, bool)` | `cookTemplateLiteral`; ok=false also for an invalid escape |
| `func GetProgramStatements(file *ast.SourceFile) []*ast.Node` | `getProgramStatements(program)` |
| `func IsElementWrite(statement *ast.Node, ref *Reference, recursive bool) bool` | `isElementWrite` (pass true for the TS default) |
| `func IsReferenceTo(ref *Reference, node *ast.Node) bool` | `isReferenceTo` |
| `func IsRequireModule(node *ast.Node, moduleNames ...string) bool` | `isRequireModule` |
| `func IsNumberLiteral(node *ast.Node) bool` | `isNumberLiteral` |
| `func IsUndefined(node *ast.Node) bool` | `isUndefined` |
| `func IsOnEnclosingTemplateDelimiterLine(node *ast.Node) bool` | `isOnEnclosingTemplateDelimiterLine` |
| `func FindFirstMatchingAncestor(node *ast.Node, predicate func(*ast.Node) bool) *ast.Node` | `findFirstMatchingAncestor` |
| `func AncestorsChain(node *ast.Node, boundaryKinds ...ast.Kind) []*ast.Node` | `ancestorsChain(node, boundaryTypes)`; all SonarJS callers (S2245, S4158) pass `new Set()` = no kinds |
| `var CollectionConstructor []string` | `collectionConstructor` |
| `var WritingMethods []string` | `writingMethods` |
| `func GetCurrentFileModuleReferences(ctx rule.RuleContext) []string` | `getCurrentFileModuleReferences(sourceCode)`; sorted, de-duplicated, NOT cached |
| `func IsRequire(node *ast.Node) bool` | `isRequire` (was unexported) |
| `func IsTypeAlias(ctx rule.RuleContext, node *ast.Node) bool` | `isTypeAlias(node, context)`; node = TypeReference |
| `func IsExactlyRepresentableAsBinaryFraction(raw string) bool` | same TS name; pass RAW source text, not Node.Text() |
| `func IsExactlyRepresentableIntegerDivision(leftValue float64, rightValue float64) bool` | same TS name |
| `func IsBinaryPlus(node *ast.Node) bool` | `isBinaryPlus` |
| `func IsArrayExpression(node *ast.Node) bool` | `isArrayExpression` |
| `func IsMethodInvocation(callExpression *ast.Node, objectIdentifierName string, methodName string, minArgs int) bool` | `isMethodInvocation`; false for a `ChainExpression` callee such as `(a?.b)(x)` |
| `func IsMethodCall(callExpr *ast.Node) bool` | `isMethodCall`; false for a `ChainExpression` callee such as `(a?.b)(x)` (`a?.b(x)` stays a method call). `IsCallingMethod` inherits this. |
| `func IsCallingMethod(callExpr *ast.Node, arity int, methodNames ...string) bool` | `isCallingMethod` |
| `func IsLiteral(node *ast.Node) bool` | `isLiteral` (and `getValueOfExpression(…, 'Literal')`) |
| `func IsStringLiteral(node *ast.Node) bool` | `isStringLiteral` |
| `func IsRegexLiteral(node *ast.Node) bool` | `isRegexLiteral` |
| `func IsDotNotation(node *ast.Node) bool` | `isDotNotation` |
| `func IsIndexNotation(node *ast.Node) bool` | `isIndexNotation` |
| `func IsObjectDestructuring(node *ast.Node) bool` | `isObjectDestructuring` |
| `func IsStaticTemplateLiteral(node *ast.Node) bool` | `isStaticTemplateLiteral` |
| `func IsSimpleRawString(node *ast.Node) bool` | `isSimpleRawString` |
| `func GetSimpleRawStringValue(node *ast.Node) string` | `getSimpleRawStringValue` |
| `func HasParent(node *ast.Node) bool` | `hasParent` |
| `func GetUniqueWriteUsage(ctx rule.RuleContext, name string, node *ast.Node) *ast.Node` | `getUniqueWriteUsage` |
| `func GetUniqueWriteReference(variable *Variable) *ast.Node` | `getUniqueWriteReference` |
| `func GetUniqueWriteUsageOrNode(ctx rule.RuleContext, node *ast.Node, recursive bool) *ast.Node` | `getUniqueWriteUsageOrNode` (pass `false` for the TS default) |
| `func GetValueOfExpression(ctx rule.RuleContext, expr *ast.Node, isType func(*ast.Node) bool, recursive bool) *ast.Node` | `getValueOfExpression(ctx, expr, 'Type', recursive)`; e.g. `sonar.IsLiteral` for `'Literal'` |
| `func GetLhsVariable(ctx rule.RuleContext, node *ast.Node) *Variable` | `getLhsVariable` |
| `func GetVariableFromScope(scope *Scope, name string) *Variable` | `getVariableFromScope` |
| `func GetVariableFromName(ctx rule.RuleContext, name string, node *ast.Node) *Variable` | `getVariableFromName` |
| `func ResolveIdentifiers(node *ast.Node, acceptShorthand bool) []*ast.Node` | `resolveIdentifiers` (pass a `ParameterDeclaration` for an ESTree param) |
| `func ResolveFromFunctionReference(ctx rule.RuleContext, functionIdentifier *ast.Node) *ast.Node` | `resolveFromFunctionReference` |
| `func ResolveFunction(ctx rule.RuleContext, node *ast.Node) *ast.Node` | `resolveFunction` |
| **estree.go** (no TS source; section 1) | |
| `func Unparen(node *ast.Node) *ast.Node` | ESTree has no parentheses |
| `func ESTreeParent(node *ast.Node) *ast.Node` | `node.parent` |
| `func HasChainExpressionParent(node *ast.Node) bool` | `parent.type === 'ChainExpression'` (maximal ESTree chain; see section 2) |
| `func Callee(call *ast.Node) *ast.Node` | `.callee` |
| `func IsMemberExpression(node *ast.Node) bool` | `type === 'MemberExpression'` |
| `func IsComputedMember(member *ast.Node) bool` | `.computed` |
| `func MemberObject(member *ast.Node) *ast.Node` | `.object` |
| `func MemberProperty(member *ast.Node) *ast.Node` | `.property` |
| `func IsOptional(node *ast.Node) bool` | `.optional` |
| `func IsAssignmentExpression(node *ast.Node) bool` | `type === 'AssignmentExpression'` |
| `func IsLogicalExpression(node *ast.Node) bool` | `type === 'LogicalExpression'` |
| `func IsSequenceExpression(node *ast.Node) bool` | `type === 'SequenceExpression'` |
| `func IsESTreeBinaryExpression(node *ast.Node) bool` | `type === 'BinaryExpression'` |
| `func IsTemplateLiteral(node *ast.Node) bool` | `type === 'TemplateLiteral'` |
| `func Init(node *ast.Node) *ast.Node` | `VariableDeclarator.init` |
| `func IsDestructuringPattern(node *ast.Node) bool` | `type === 'ObjectPattern' \| 'ArrayPattern'` for object/array literals |
| **ancestor.go** | |
| `func FindFirstMatchingLocalAncestor(node *ast.Node, predicate func(*ast.Node) bool) *ast.Node` | `findFirstMatchingLocalAncestor` |
| `func GetParent(ctx rule.RuleContext, node *ast.Node) *ast.Node` | `getParent` |
| `func ChildrenOf(node *ast.Node) []*ast.Node` | `childrenOf(node, visitorKeys)` |
| `func IsTsAncestor(candidate *ast.Node, node *ast.Node) bool` | `isTsAncestor` |
| **type.go** | |
| `func GetTypeFromTreeNode(ctx rule.RuleContext, node *ast.Node) *checker.Type` | `getTypeFromTreeNode` |
| `func GetSignatureFromCallee(ctx rule.RuleContext, node *ast.Node) *checker.Signature` | `getSignatureFromCallee` (call-like node only; may be nil) |
| `func GetTypeAsString(ctx rule.RuleContext, node *ast.Node) string` | `getTypeAsString` |
| `func IsArray(ctx rule.RuleContext, node *ast.Node) bool` | `isArray` |
| `func IsTypedArray(ctx rule.RuleContext, node *ast.Node) bool` | `isTypedArray` |
| `func IsThenable(ctx rule.RuleContext, node *ast.Node) bool` | `isThenable` |
| `func IsString(ctx rule.RuleContext, node *ast.Node) bool` | `isString` |
| `func IsNumber(ctx rule.RuleContext, node *ast.Node) bool` | `isNumber` |
| `func IsThenableOrThenableUnion(ctx rule.RuleContext, node *ast.Node) bool` | `isThenableOrThenableUnion` |
| `func HasThenMethod(t *checker.Type, typeChecker *checker.Checker) bool` | `hasThenMethod` |
| `func IsBooleanType(t *checker.Type) bool` | `isBooleanType` |
| `func IsBooleanTrueType(t *checker.Type) bool` | `isBooleanTrueType` |
| `func IsAny(t *checker.Type) bool` | `isAny` |
| `func IsAnyOrUnknownType(t *checker.Type) bool` | `isAnyOrUnknownType` |
| `func IsStringType(t *checker.Type) bool` | `isStringType` |
| `func IsNumberType(t *checker.Type) bool` | `isNumberType` |
| `func IsBigIntType(t *checker.Type) bool` | `isBigIntType` |
| (none: use `rule.RuleContext`) | `type RuleContext` (type.ts) |
| **location.go** | |
| `type IssueLocation struct{ Range core.TextRange; Message string }` | `IssueLocation` |
| `type ReportDescriptor struct{…}` | `Rule.ReportDescriptor` |
| `type MessageData struct{ Key, Value string }` | `data` entries |
| `func Report(ctx rule.RuleContext, reportDescriptor ReportDescriptor, secondaryLocations []IssueLocation)` | `report` |
| `func ToSecondaryLocation(file *ast.SourceFile, startLoc *ast.Node, message string) IssueLocation` | `toSecondaryLocation(start[, message])` |
| `func ToSecondaryLocationSpan(file *ast.SourceFile, startLoc *ast.Node, endLoc *ast.Node, message string) IssueLocation` | `toSecondaryLocation(start, end[, message])` |
| `func ToSecondaryLocationRange(r core.TextRange, message string) IssueLocation` | `toSecondaryLocation({loc}/token[, message])` |
| `func ExpandMessage(message string, data ...MessageData) string` | `expandMessage` |
| `func GetMainFunctionTokenLocation(file *ast.SourceFile, fn *ast.Node, parent *ast.Node) core.TextRange` | `getMainFunctionTokenLocation` |
| `func GetLineAndColumn(file *ast.SourceFile, pos int) (line int, column int)` | `node.loc.start.line/column` |
| **parser_services.go** | |
| `func IsRequiredParserServices(ctx rule.RuleContext) bool` | `isRequiredParserServices`; the type `RequiredParserServices` becomes `rule.RuleContext` |
| **module.go** | |
| `func GetFullyQualifiedName(ctx rule.RuleContext, node *ast.Node) (string, bool)` | `getFullyQualifiedName(context, node)` |
| `func RemoveNodePrefixIfExists(fqn string) string` | `removeNodePrefixIfExists` (non-null input) |
| `func GetCurrentFileImports(ctx rule.RuleContext) []string` | `getCurrentFileImports(context)` (was internal); sorted copy, not insertion order |
| `func ImportsModule(ctx rule.RuleContext, moduleNames []string) bool` | `importsModule` |
| `func ImportsOrDependsOnModule(ctx rule.RuleContext, imports []string, dependencies []string) bool` | `importsOrDependsOnModule` |
| **module_ts.go** | |
| `func GetFullyQualifiedNameTS(ctx rule.RuleContext, rootNode *ast.Node) (string, bool)` | `getFullyQualifiedNameTS(services, rootNode)` |
| **dependencies.go** | |
| `type DependencySet struct{…}`; `(*DependencySet).Has(name string) bool`; `(*DependencySet).Names() []string` | `DependenciesList` (names only) |
| `func GetDependenciesSanitizePaths(ctx rule.RuleContext) *DependencySet` | `getDependenciesSanitizePaths` |
| **collection.go** | |
| `func Last[T any](arr []T) T` | `last` |
| **type_origin.go** | |
| `type TypeOrigin struct{ Internal, External []*ast.Node }` | `TypeOrigin` |
| `func ClassifyTypesByOrigin(ctx rule.RuleContext, typeNode *ast.Node) TypeOrigin` | `classifyTypesByOrigin` |
| **reaching_definitions.go** | |
| `func GetVariableFromIdentifier(identifier *ast.Node, scope *Scope) *Variable` | `getVariableFromIdentifier` (scope plus one upper level only) |
| **scope.go** (section 4) | |
| `type ScopeManager`, `(*ScopeManager).Acquire(node *ast.Node, inner bool) *Scope`, `(*ScopeManager).GetScope(node *ast.Node) *Scope` | `sourceCode.scopeManager`, `.acquire`, `sourceCode.getScope` |
| `func GetScopeManager(ctx rule.RuleContext) *ScopeManager` | `context.sourceCode.scopeManager` |
| `func GetScope(ctx rule.RuleContext, node *ast.Node) *Scope` | `context.sourceCode.getScope(node)` |
| `type Scope`, `(*Scope).FindVariable(name string) *Variable` | `Scope.Scope`, `scope.variables.find(...)`, `scope.set.get(...)` |
| `type Variable`, `type Reference` (+ `IsWrite`, `IsRead`, `IsWriteOnly`, `IsReadOnly`, `IsReadWrite`), `type Definition` | `Scope.Variable`, `Scope.Reference`, `Scope.Definition` |
| `type ScopeType` + 14 constants, `type DefinitionType` + 11 constants | the `scope.type` / `def.type` strings |
| **offsets.go** | |
| `func UTF16Length(s string) int`, `func UTF16IndexToByteOffset(s string, utf16Index int) int`, `func ByteOffsetToUTF16Index(s string, byteOffset int) int` | JS string index arithmetic |


### Subpackage `testinglibrary` (import `github.com/typescript-eslint/tsgolint/internal/sonar/testinglibrary`)

| Go signature | Replaces (TS) |
|---|---|
| `var TestingLibraryModules []string` (read-only, never write) | `TESTING_LIBRARY_MODULES` |
| `type DirectTestingLibraryBindingOptions struct { AllowNamespaceImport bool; AllowSubpathImport bool }` | `DirectTestingLibraryBindingOptions` |
| `func IsDirectTestingLibraryBinding(ctx rule.RuleContext, node *ast.Node, importedName string, options DirectTestingLibraryBindingOptions) bool` | `isDirectTestingLibraryBinding` |
| `func ImportsTestingLibrary(ctx rule.RuleContext) bool` | `importsTestingLibrary` |

### Subpackage `aws` (import `github.com/typescript-eslint/tsgolint/internal/sonar/aws`)

| Go signature | Replaces (TS) |
|---|---|
| `type FullyQualifiedName = string` | `FullyQualifiedName` |
| `type Consumer struct { FunctionName string; Methods []string; CallExpression func(ctx rule.RuleContext, expr *ast.Node, fqn string); NewExpression func(ctx rule.RuleContext, expr *ast.Node) }` | `AwsCdkConsumer` / `AwsCdkCallback` (object form; the function form is `NewConsumer`) |
| `type ConsumerEntry struct { FQN FullyQualifiedName; Consumer Consumer }` | one entry of `AwsCdkConsumerMap` (ordered slice instead of a JS object) |
| `func NewConsumer(f func(ctx rule.RuleContext, expr *ast.Node)) Consumer` | a plain function consumer `(expr, ctx) => void` (matches `new` only) |
| `func Template(name string, factory func(ctx rule.RuleContext) []ConsumerEntry) rule.Rule` | `AwsCdkTemplate(ctx => map, meta)` |
| `func StaticTemplate(name string, entries []ConsumerEntry) rule.Rule` | `AwsCdkTemplate(map, meta)` |
| `type PrimitiveValues struct { Invalid, Valid []any; CaseInsensitive bool }` | `Values` for `primitives` (`case_insensitive`) |
| `type FQNValues struct { Invalid, Valid []FullyQualifiedName }` | `Values` for `fqns` |
| `type ValuesByType struct { Primitives *PrimitiveValues; FQNs *FQNValues; CustomChecker func(ctx rule.RuleContext, node *ast.Node) bool }` | `ValuesByType` |
| `type Checker func(ctx rule.RuleContext, expr *ast.Node) *ast.Node` | the function returned by `AwsCdkCheckArguments` |
| `func (c Checker) CallConsumer() func(ctx rule.RuleContext, expr *ast.Node, fqn string)` | passing the checker as `callExpression` of an object consumer |
| `func (c Checker) Consumer() func(ctx rule.RuleContext, expr *ast.Node)` | passing the checker as a function consumer or `newExpression` |
| `type CheckOption func(*checkConfig)`; `func WithSilent() CheckOption`; `func WithPosition(position int) CheckOption` | the `silent` and `position` parameters of `AwsCdkCheckArguments` (defaults: not silent, position 2) |
| `func CheckArguments(messages []rule.RuleMessage, needsProps bool, propertyPath []string, values *ValuesByType, options ...CheckOption) Checker` | `AwsCdkCheckArguments(messageId, needsProps, propertyName, values, silent, position)` |
| `func GetLiteralValue(ctx rule.RuleContext, node *ast.Node) *ast.Node` | `getLiteralValue` |
| `func NormalizeFQN(fqn FullyQualifiedName) FullyQualifiedName` | `normalizeFQN` (for the optional form call it when `GetFullyQualifiedName` reports ok) |
| `func MergeListeners(listeners ...rule.RuleListeners) rule.RuleListeners` | `mergeRules(...listeners)` (TS takes listener objects) |
| `func MergeRules(name string, rules ...rule.Rule) rule.Rule` | the S4423 / S5332 idiom `create(ctx) { return mergeRules(a.create(ctx), b.create(ctx)) }` plus the hand-merged `meta.messages` |

### Subpackage `secrets` (import `github.com/typescript-eslint/tsgolint/internal/sonar/secrets`)

| Go signature | Replaces (TS) |
|---|---|
| `func IsExcludedSecretValue(value string) bool` | `isExcludedSecretValue` (helpers/secret-exclusion.ts) |
| `func CompiledPatterns() []Pattern` (`type Pattern struct{ Source string; Match func(value string) bool }`) | `compiledPatterns` |
| `func UnsupportedPatterns() []string` | `unsupportedPatterns` |
| `func ShannonEntropy(str string) float64` | `shannonEntropy` (helpers/entropy.ts) |

### Package `internal/sonar/testing` additions from H7a (test-frameworks, mocha, ava, node:test, playwright, vitest, mocha-style)

| Go signature | Replaces (TS) |
|---|---|
| `type TestCase struct{Node, Callback *ast.Node}` | `TestCase` (mocha.ts) |
| `func IsTestConstruct(node *ast.Node, constructs []string) bool` (nil = TS default list) | `isTestConstruct` |
| `func ExtractTestCase(node *ast.Node) *TestCase` | `extractTestCase` (mocha.ts) |
| `func IsTestCase(node *ast.Node) bool` | `isTestCase` |
| `func IsDescribeCase(node *ast.Node) bool` | `isDescribeCase` |
| `func IsLifecycleHook(node *ast.Node) bool` | `isLifecycleHook` |
| `var TestFrameworkStructureFunctions map[string]struct{}` (read-only) | `TEST_FRAMEWORK_STRUCTURE_FUNCTIONS` |
| `func IsTestFrameworkCall(node *ast.Node) bool` | `isTestFrameworkCall` |
| `type FrameworkTestCase struct{TestCase; Framework string}` | `FrameworkTestCase` |
| `type TestDeclaration struct{Runs bool; Modifier string; GetTestCase func() *FrameworkTestCase}` | `TestDeclaration` |
| `type TestDeclarationLookup func(call *ast.Node) *TestDeclaration`; `func GetTestDeclarationLookup(ctx rule.RuleContext) TestDeclarationLookup` (nil = undefined) | `getTestDeclarationLookup` |
| `type SkippedTest struct{Node *ast.Node; HasReason bool; CommentTarget *ast.Node}` | `SkippedTest` |
| `func AvaIsEnabled(ctx) bool` | `isAvaEnabled` |
| `func AvaGetTestDeclaration(ctx, call) (runs bool, modifier string, ok bool)` | ava `getTestDeclaration` |
| `func AvaExtractTestCase(ctx, call) *TestCase` | ava `extractTestCase` |
| `func AvaIsAssertion(ctx, node, testCase *FrameworkTestCase) bool` | ava `isAssertion` |
| `func AvaGetAsyncAssertionNode(ctx, node, callback *ast.Node) *ast.Node` | ava `getAsyncAssertionNode` |
| `func NodeTestIsAssertion(ctx, node) bool` | node-test `isAssertion` |
| `func NodeTestGetSkippedTests(ctx, call) []SkippedTest` (nil = undefined, empty non-nil = []) | node-test `getSkippedTests` |
| `func VitestIsAssertion(ctx, node) bool`; `func VitestIsSkippedTest(node) bool`; `var VitestTypeLevelRoots []string` | vitest `isAssertion`, `isSkippedTest`, `TYPE_LEVEL_ROOTS` |
| `func PlaywrightIsDescribe(node) bool`; `PlaywrightIsSkippedTest(node) bool`; `PlaywrightIsExpectFqn(fqn string) bool` ("" = null) | playwright `isDescribe`, `isSkippedTest`, `isExpectFqn` |
| `func IsJasmineSkippedTest / IsJestSkippedTest / IsMochaSkippedTest(node) bool` | mocha-style `isJasmineSkippedTest` etc. |
| `var SuiteFunctionNames []string` (read-only) | `SUITE_FUNCTION_NAMES` |
| `var SupportedTestFrameworks []string` (read-only) | `SUPPORTED_TEST_FRAMEWORKS` |
| `var PlaywrightTestModifiers map[string]struct{}` (read-only) | `PLAYWRIGHT_TEST_MODIFIERS` |
| `type MochaCalleeParts struct{Base *ast.Node; Modifiers []string}`; `func GetMochaCalleeParts(node *ast.Node) *MochaCalleeParts` (nil = undefined) | `getMochaCalleeParts` |
| `func CollectMemberChain(node *ast.Node) (base *ast.Node, qualifiers []string)` | `collectMemberChain` |
| `func IsMochaTestConstruct(ctx rule.RuleContext, node *ast.Node, constructs []string, allowParameterized bool) bool` | `isMochaTestConstruct` (`{allowParameterized}` option as bool) |
| `func GetPlaywrightTestQualifiers(ctx rule.RuleContext, node *ast.Node) []string` (nil = undefined) | `getPlaywrightTestQualifiers` |
| `type ParameterizedTestFramework string`; `type ParameterizedTestFrameworks struct{Bun, Jest, Vitest bool}` | `ParameterizedTestFramework`, `Record<ParameterizedTestFramework, boolean>` |
| `func GetParameterizedTestFrameworks(ctx rule.RuleContext) ParameterizedTestFrameworks` | `getParameterizedTestFrameworks` |
| `func HasCallback(node *ast.Node) bool` | `hasCallback` |
| `func HasSupportedParameterizedCallback(ctx rule.RuleContext, node *ast.Node) bool` | `hasSupportedParameterizedCallback` |
| `func IsSupportedParameterizedDeclaration(ctx rule.RuleContext, node *ast.Node, activeFrameworks ParameterizedTestFrameworks) bool` | `isSupportedParameterizedDeclaration` |
| `func GetStaticTitle(node *ast.Node) (string, bool)` (ok=false = undefined) | `getStaticTitle` |

### Subpackage `equivalence` (import `github.com/typescript-eslint/tsgolint/internal/sonar/equivalence`)

For many comparisons in one file (e.g. pairwise function bodies), create one `TokenCache` per file inside `Run` and use its methods; the package-level functions rescan every call.

| Go signature | Replaces (TS) |
|---|---|
| `type Token struct { Type, Value string; Start, End int }` + `func (t Token) Range() core.TextRange` | ESLint `AST.Token` (`type`, `value`, `range`); Start/End are UTF-8 byte offsets |
| `type TokenComparator func(first, second Token) bool` | `TokenComparator` |
| `func AreEquivalent(file *ast.SourceFile, first, second *ast.Node, tokenComparator TokenComparator) bool` | `areEquivalent(first, second, sourceCode, tokenComparator)` for two nodes; nil comparator = TS default (same value); pass `ctx.SourceFile` |
| `func AreEquivalentLists(file *ast.SourceFile, first, second []*ast.Node, tokenComparator TokenComparator) bool` | `areEquivalent` for two `Node[]` |
| `func GetTokens(file *ast.SourceFile, node *ast.Node) []Token` | `sourceCode.getTokens(node)`; `GetTokens(file, lit)[0]` is `sourceCode.getFirstToken(lit)` (S5976 `tokenRangeKey` = `Start:End`) |
| `func CollectIfBranches(node *ast.Node) (branches []*ast.Node, endsWithElse bool)` | `collectIfBranches` |
| `func CollectSwitchBranches(node *ast.Node) (branches [][]*ast.Node, endsWithDefault bool)` | `collectSwitchBranches` |
| `func TakeWithoutBreak(nodes []*ast.Node) []*ast.Node` | `takeWithoutBreak` (returns a sub-slice, do not append) |
| `type TokenCache struct{...}`; `func NewTokenCache(file *ast.SourceFile) *TokenCache` | Go-only: per-file memo of `GetTokens` (create in `Run`) |
| `func (c *TokenCache) Tokens(node *ast.Node) []Token` | `sourceCode.getTokens(node)` (cached) |
| `func (c *TokenCache) AreEquivalent(first, second *ast.Node, cmp TokenComparator) bool`; `func (c *TokenCache) AreEquivalentLists(first, second []*ast.Node, cmp TokenComparator) bool` | `areEquivalent` (cached) |
| `func (c *TokenCache) Line(offset int) int`; `func LineOf(file *ast.SourceFile, offset int) int` | `token.loc.start.line` = Line(tok.Start); `loc.end.line` = Line(tok.End-1) (1-based) |

### Subpackage `jsx` (import `github.com/typescript-eslint/tsgolint/internal/sonar/jsx`)

| Go signature | Replaces (TS) |
|---|---|
| `func IsJsxElement(node *ast.Node) bool` | ESTree `type === 'JSXElement'` (JsxElement or JsxSelfClosingElement). Go-only adapter |
| `func IsJsxOpeningElement(node *ast.Node) bool` | ESTree `type === 'JSXOpeningElement'` (JsxOpeningElement or JsxSelfClosingElement). Go-only |
| `func OpeningElement(element *ast.Node) *ast.Node` | `JSXElement.openingElement` (self-closing: itself). Go-only |
| `func ElementOf(opening *ast.Node) *ast.Node` | `JSXOpeningElement.parent`. Go-only |
| `func Attributes(opening *ast.Node) []*ast.Node` | `JSXOpeningElement.attributes`. Go-only |
| `func Children(node *ast.Node) []*ast.Node` | `children` of JSXElement/JSXFragment. Go-only |
| `func IsJsxEmptyExpression(node *ast.Node) bool` | container with `JSXEmptyExpression`. Go-only |
| `func IsJsxExpressionContainer(node *ast.Node) bool` | `type === 'JSXExpressionContainer'` (not the `{...x}` spread child). Go-only |
| `func JsxTextValue(node *ast.Node) string` | `JSXText.value` (entity decoded). Go-only |
| `func GetJsxShortCircuitNodes(logicalExpression *ast.Node) ([]*ast.Node, bool)` | `getJsxShortCircuitNodes` (ok=false is null) |
| `func SomeRenderedJsxDescendant(element *ast.Node, predicate func(*ast.Node) bool, shouldPrune func(*ast.Node) bool) bool` | `someRenderedJsxDescendant` (shouldPrune may be nil) |
| `func GetConditionalBranchRoot(parent *ast.Node, child *ast.Node) *ast.Node` | `getConditionalBranchRoot` (switch-case parent is KindCaseClause/KindDefaultClause; root is the SwitchStatement) |
| `func IsArgumentOfRenderingCall(node *ast.Node) bool` | `isArgumentOfRenderingCall` |
| `func IsJsxIdentifierNamed(name *ast.Node, values ...string) bool` | `isJsxIdentifierNamed` |
| `func IsJsxElementNamed(node *ast.Node, tagNames ...string) bool` | `isJsxElementNamed` |
| `func GetStaticText(value AttributeValue) (string, bool)` | `getStaticText` (ok=false is undefined) |
| `var HidingAttributes []string` | `HIDING_ATTRIBUTES` |
| `type HiddenState string` + `HiddenStateHidden/Visible/Unknown` | `HiddenState` |
| `func GetFirstConcreteRole(roleValue string) (string, bool)` | `getFirstConcreteRole` |
| `func IsPresentationTable(ctx rule.RuleContext, node *ast.Node) bool` | `isPresentationTable` |
| `func GetRole(node *ast.Node) (string, bool)` | `getRole` |
| `func HasAccessibleNameAttribute(attributes []*ast.Node, name string) bool` | `hasAccessibleNameAttribute` |
| `func HasAccessibleName(node *ast.Node) bool` | `hasAccessibleName` |
| `type A11ySettings struct{ PolymorphicPropName string; PolymorphicAllowList []string; Components map[string]string }` | `settings['jsx-a11y']` |
| `func GetElementType(ctx rule.RuleContext) func(node *ast.Node) string` | `getElementType(context)` with no settings |
| `func GetElementTypeWithSettings(ctx rule.RuleContext, settings A11ySettings) func(node *ast.Node) string` | `getElementType(context)` with settings |
| `func GetHiddenState(node *ast.Node, ctx rule.RuleContext) HiddenState` | `getHiddenState` |
| `func GetOwnHiddenState(attributes []*ast.Node, ctx rule.RuleContext) HiddenState` | `getOwnHiddenState` |
| `type TableCell struct{ IsHeader bool; Headers []string; ID string; HasID bool; Node *ast.Node; InternalNodeID int }` | `TableCell` (Headers nil = undefined) |
| `func ComputeGrid(ctx rule.RuleContext, tree *ast.Node) ([][]TableCell, bool)` | `computeGrid` (ok=false is null; empty grid is `([], true)`) |
| `func IsHtmlElement(node *ast.Node) bool` | `isHtmlElement` |
| `type AttributeValueKind`, `AttributeValueNull/Literal/Expression/Element`; `type AttributeValue struct{ Kind; Node *ast.Node }`; `type Attribute struct{ Node *ast.Node; Value AttributeValue }` | ESTree `JSXAttribute` / `.value` (Expression node nil = JSXEmptyExpression; Attribute.Node may be an object-literal member for a spread-derived attribute) |
| `func GetProp(props []*ast.Node, prop string) *Attribute` | jsx-ast-utils `getProp` (ignoreCase true; nil = undefined) |
| `func PropName(attribute *ast.Node) string` | `propName` |
| `func ElementType(node *ast.Node) string` | `elementType` |
| `func GetLiteralPropValue(attribute *Attribute) Value` | `getLiteralPropValue` |
| `func GetPropValue(attribute *Attribute) Value` | `getPropValue` |
| `type Value`, `ValueType` (`ValueUndefined..ValueFunction`), methods `String() string` (JS `String(v)`), `Truthy() bool` (`Boolean(v)`), `IsString() bool`; fields Type/Bool/Number/Str/Items/Keys | a JS value |
| `func ParseInt(s string) float64` | `Number.parseInt(s)` |
| `func UnescapeStringLiteralText(text string) string` | typescript-estree `unescapeStringLiteralText` |

### Package `internal/sonar/regex` additions from H1 (full regexpp 4.12.4 AST, visitor, rule template)

Worked example (S6035) and full details: docs/superpowers/sdd/reports/H1-report.md.

| Go signature | Replaces (TS) |
|---|---|
| `type Node interface { Type() string; NodeStart() int; NodeEnd() int; NodeRaw() string; NodeParent() Node }` (unexported `setParent`) | `AST.Node` (`type`, `start`, `end`, `raw`, `parent`) |
| `type Alternation interface { Node; GetAlternatives() []*Alternative }` (implemented by `*Pattern`, `*Group`, `*CapturingGroup`, `*Assertion`) | `Alternation` (alternation.ts) |
| `type RegExpLiteral struct { Start, End int; Raw string; Parent Node; Pattern *Pattern; Flags *Flags }` | `AST.RegExpLiteral` |
| `type Pattern struct { Start, End int; Raw string; Parent Node; Alternatives []*Alternative }` | `AST.Pattern` |
| `type Alternative struct { ...; Parent Node; Elements []Node }` | `AST.Alternative` |
| `type Group struct { ...; Parent Node; Modifiers *Modifiers; Alternatives []*Alternative }` | `AST.Group` |
| `type CapturingGroup struct { ...; Parent Node; Name string; HasName bool; Alternatives []*Alternative; References []*Backreference }` | `AST.CapturingGroup` |
| `type Assertion struct { ...; Parent Node; Kind string; Negate bool; Alternatives []*Alternative }` (Kind: `start`,`end`,`word`,`lookahead`,`lookbehind`) | `AST.Assertion` (all four sub-types) |
| `type Quantifier struct { ...; Parent Node; Min, Max float64; Greedy bool; Element Node }` (`Max` may be `math.Inf(1)`) | `AST.Quantifier` |
| `type CharacterClass struct { ...; Parent Node; UnicodeSets, Negate bool; Elements []Node }` | `AST.CharacterClass` |
| `type CharacterClassRange struct { ...; Parent Node; Min, Max *Character }` | `AST.CharacterClassRange` |
| `type CharacterSet struct { ...; Parent Node; Kind string; Negate, Strings bool; Key, Value string; HasValue bool }` (Kind: `any`,`digit`,`space`,`word`,`property`) | `AST.CharacterSet` (all sub-types) |
| `type ExpressionCharacterClass struct { ...; Negate bool; Expression Node }` | `AST.ExpressionCharacterClass` |
| `type ClassIntersection struct { ...; Left, Right Node }`, `type ClassSubtraction struct { ...; Left, Right Node }` | `AST.ClassIntersection`, `AST.ClassSubtraction` |
| `type ClassStringDisjunction struct { ...; Alternatives []*StringAlternative }`, `type StringAlternative struct { ...; Elements []*Character }` | `AST.ClassStringDisjunction`, `AST.StringAlternative` |
| `type Character struct { ...; Value int }` | `AST.Character` |
| `type Backreference struct { ...; RefIsName bool; RefNumber int; RefName string; Ambiguous bool; Resolved []*CapturingGroup }` (unchanged fields, plus `Parent`) | `AST.Backreference` |
| `type Modifiers struct { ...; Add, Remove *ModifierFlags }`, `type ModifierFlags struct { ...; DotAll, IgnoreCase, Multiline bool }` | `AST.Modifiers`, `AST.ModifierFlags` |
| `type Flags struct { ...; Parent Node; Global, IgnoreCase, ... bool }` (unchanged fields, plus `Parent`) | `AST.Flags` |
| `type RegExpVisitorHandlers struct { OnXxxEnter, OnXxxLeave func(node *Xxx) }` for the 20 node types (40 fields) | `RegExpVisitor.Handlers` |
| `func VisitRegExpAST(node Node, handlers RegExpVisitorHandlers)` (was `*RegExpLiteral`; source compatible) | `visitRegExpAST` |
| `type RegexRuleContext struct { rule.RuleContext; Node *ast.Node; Options any }` | `RegexRuleContext` (`context.node`) |
| `type RegexReportDescriptor struct { Message rule.RuleMessage; RegexpNode Node; Node *ast.Node; Offset [2]int; Fixes func() []rule.RuleFix; Suggestions func() []rule.RuleSuggestion }` | `RegexReportDescriptor` |
| `func (context *RegexRuleContext) ReportRegExpNode(descriptor RegexReportDescriptor, secondaryLocations ...sonar.IssueLocation)` | `context.reportRegExpNode` |
| `func CreateRegExpRule(name string, handlers func(context *RegexRuleContext) RegExpVisitorHandlers) rule.Rule` | `createRegExpRule` |
| `type SimplifiedRegexCharacterClass struct{...}`; `func NewSimplifiedRegexCharacterClass(flags *Flags, element ...Node) *SimplifiedRegexCharacterClass`; `func (c *SimplifiedRegexCharacterClass) Add(element Node)`; `func (c *SimplifiedRegexCharacterClass) FindIntersections(that *SimplifiedRegexCharacterClass) []Node` | `SimplifiedRegexCharacterClass` (constructor, `add`, `findIntersections`) |

### Package `internal/sonar/testing` additions from H7b (assertion frameworks) and subpackage `calltodeclaration`

Not ported (no consumer): every `isTSAssertion*` path, `isTypeScriptAssertionEvidence`, AssertionExecution helpers, `allAssertionFrameworks(overrides)` (the Go form takes no overrides). Hoist `AllAssertionFrameworks()` out of per-node code: it allocates.

| Go signature | Replaces (TS) |
|---|---|
| `type AssertionFramework string` + consts `AssertionFrameworkAva, Angular, Chai, Sinon, Supertest, NodeAssert, NodeTest, Uvu, Vitest, Cypress, GlobalExpect, AwsCdk` | keys of `assertionFrameworks` |
| `type AssertionEvidenceProfile map[AssertionFramework]struct{}` | `AssertionEvidenceProfile` (no extension value) |
| `func AllAssertionFrameworks() AssertionEvidenceProfile` | `allAssertionFrameworks()` (no overrides) |
| `func HasAssertionEvidenceSource(ctx rule.RuleContext, profile AssertionEvidenceProfile) bool` | `hasAssertionEvidenceSource` |
| `func IsAssertionEvidence(ctx rule.RuleContext, node *ast.Node, profile AssertionEvidenceProfile, testCase *FrameworkTestCase) bool` (nil testCase = undefined) | `isAssertionEvidence` |
| `func IsGlobalExpectAssertion(ctx, node *ast.Node) bool` (node must be a call) | `isGlobalExpectAssertion` |
| `func IsNodeAssertAssertion(ctx, node *ast.Node) bool` | `isNodeAssertAssertion` |
| `func AwsCdkIsAssertion(ctx, node *ast.Node) bool` | assertions-aws-cdk `isAssertion` |
| `func ChaiIsAssertion(ctx, node *ast.Node) bool` | chai `isAssertion` |
| `func CypressIsAssertion(ctx, node *ast.Node) bool`; `func CypressChainStartsWithCy(node *ast.Node) bool` | cypress `isAssertion`, `chainStartsWithCy` |
| `func SinonIsAssertion(ctx, node *ast.Node) bool` | sinon `isAssertion` |
| `func SupertestIsAssertion(ctx, node *ast.Node) bool` | supertest `isAssertion` |
| `func UvuIsAssertion(ctx, node *ast.Node) bool` | uvu `isAssertion` |
| `func FollowCallToDeclaration(ctx rule.RuleContext, call *ast.Node) *ast.Node` | `followCallToDeclaration` (nil = undefined) |
| `func FollowReferenceToDeclaration(ctx rule.RuleContext, node *ast.Node) *ast.Node` | `followReferenceToDeclaration` |
| `func FollowCallToImplementation(ctx rule.RuleContext, call *ast.Node) *ast.Node` | `followCallToImplementation` |
| `func FollowTypeScriptCallToImplementation(call *ast.Node, typeChecker *checker.Checker) *ast.Node` | `followTypeScriptCallToImplementation` |
| `func HasBody(declaration *ast.Node) bool` | `hasBody` |
| `func IsFunctionLikeDeclaration(declaration *ast.Node) bool` | `isFunctionLikeDeclaration` |

### Subpackage `scslre` (import `github.com/typescript-eslint/tsgolint/internal/sonar/scslre`, plus `scslre/refa`, `scslre/regexpastanalysis`)

Package `scslre`:

| Go signature | Replaces (TS) |
|---|---|
| `func Analyse(literal *regex.RegExpLiteral, options Options) (*Result, error)` | `analyse(node)` of scslre (called with a regexpp AST) inside the rules' try/catch; the error is the TS throw (`*refa.JSError`) or `ErrUnsupportedStrings`; on error the rules skip the regex |
| `type Result struct { Reports []Report }` | `AnalysisResult` (only `reports`) |
| `type Report struct { Type string; Exponential bool; Character *refa.CharSet; StartQuant, EndQuant, Quant, ParentQuant *regex.Quantifier }` | `Report` = `TradeReport \| SelfReport \| MoveReport` (`type`, `exponential`, `character.set`, quantifier fields) |
| `const TypeTrade, TypeSelf, TypeMove = "Trade", "Self", "Move"` | `Report["type"]` |
| `type Options struct { AssumeRejectingSuffix bool }` | `AnalysisOptions` (`assumeRejectingSuffix` only) |
| `var ErrUnsupportedStrings error` | none (documented subset limit) |

How the rules use it: S5852 reports iff any `Reports[i].Exponential`; S8786 reports iff some report is not exponential and none is. Both must treat `err != nil` as "skip this regex".

Package `scslre/refa` (internal building blocks; rule code only needs `scslre.Analyse`):

| Go signature | Replaces (TS) |
|---|---|
| `type Char = int`; `type CharRange struct{ Min, Max Char }`; `type CharSet struct{...}` | refa `Char`, `CharRange`, `CharSet` |
| `func Empty(maximum Char) *CharSet`; `func All(maximum Char) *CharSet`; `func FromCharacters(maximum Char, characters []Char) *CharSet`; `func FromRange(maximum Char, r CharRange) *CharSet`; `func FromCharacter(maximum Char, c Char) *CharSet` | `CharSet.empty/all/fromCharacters/fromRange/fromCharacter` |
| `(cs *CharSet) Maximum() Char`, `Ranges() []CharRange`, `IsEmpty() bool`, `IsAll() bool`, `Size() int`, `Equals(*CharSet) bool`, `Has(Char) bool` | `maximum`, `ranges`, `isEmpty`, `isAll`, `size`, `equals`, `has` |
| `(cs *CharSet) Negate() *CharSet`, `Union(...*CharSet) *CharSet`, `UnionRanges([]CharRange) *CharSet`, `Intersect(*CharSet) *CharSet`, `Without(*CharSet) *CharSet` | `negate`, `union`, `intersect`, `without` |
| `(cs *CharSet) IsSupersetOf(*CharSet) bool`, `IsSubsetOf(*CharSet) bool`, `IsDisjointWith(*CharSet) bool`, `IsDisjointWithRange(CharRange) bool` | `isSupersetOf`, `isSubsetOf`, `isDisjointWith` |
| `type Flags struct{ DotAll, Global, HasIndices, IgnoreCase, Multiline, Sticky, Unicode, UnicodeSets bool }`; `func FlagsFromAST(*regex.Flags) Flags`; `func IsFlags(Flags) bool`; `(Flags) IsUnicodeMode() bool` | `JS.UncheckedFlags`, `JS.isFlags` |
| `type CharEnv struct{...}`; `func GetCharEnv(Flags) *CharEnv`; `(*CharEnv) Fold(Char) []Char`, `CaseVarying() *CharSet`, `WithCaseVaryingCharacters(*CharSet) *CharSet` | `getCharEnv`, `CharEnv` |
| `type PredefinedCharacterSet struct{ Kind string; Negate bool; Key, Value string; HasValue, Strings bool }`; `type CharSetItem`; `func CharItem(Char)`, `RangeItem(min, max Char)`, `SetItem(PredefinedCharacterSet) CharSetItem`; `func CreateCharSet([]CharSetItem, Flags) *CharSet` | `JS.createCharSet` |
| `type UnicodeSet struct{...}`; `func EmptyUnicodeSet(Char) *UnicodeSet`; `func UnicodeSetFromChars(*CharSet) *UnicodeSet`; `(u *UnicodeSet) Chars() *CharSet`, `Maximum() Char`, `IsEmpty() bool`, `Union(...*UnicodeSet)`, `Intersect(*UnicodeSet)`, `Without(*UnicodeSet) *UnicodeSet`, `GetLengthRange() (min, max int, ok bool)` | `JS.UnicodeSet` (no strings) |
| `func ParseUnicodeSet(regex.Node, Flags) *UnicodeSet`; `func ParseCharSet(regex.Node, Flags) *CharSet` | `JS.parseUnicodeSet`, `JS.parseCharSet` |
| `type JSError struct{ Message string; Unsupported bool }`; `func Throw(format string, args ...any)`; `func ThrowUnsupported(format string, args ...any)` | TS `throw new Error(...)` |

Package `scslre/regexpastanalysis`:

| Go signature | Replaces (TS) |
|---|---|
| `type MatchingDirection string` (`LTR`, `RTL`); `func GetMatchingDirection(regex.Node) MatchingDirection`; `func InvertMatchingDirection(MatchingDirection) MatchingDirection`; `func GetMatchingDirectionFromAssertionKind(kind string) MatchingDirection` | `MatchingDirection`, `getMatchingDirection`, `invertMatchingDirection`, `getMatchingDirectionFromAssertionKind` |
| `func FollowPaths[S any](start regex.Node, startMode string, initialState S, operations FollowOperations[S], direction MatchingDirection) S`; `type FollowOperations[S any] struct{ Fork, Join, Assert, Enter, Leave, EndPath, ContinueInto, ContinueAfter, ContinueOutside func(...) }`; `type FollowEndReason string` | `followPaths`, `FollowOperations`, `FollowEndReason` |
| `func GetFirstCharAfter(afterThis regex.Node, direction MatchingDirection, flags refa.Flags) FirstLookChar`; `type FirstLookChar struct{ Char *refa.CharSet; Edge, Exact bool }`; `type FirstConsumedChar struct{...}` | `getFirstCharAfter`, `FirstLookChar`, `FirstConsumedChar` |
| `func CharsMaxChar/CharsEmpty/CharsAll/CharsLineTerminator/CharsWord/CharsDigit/CharsSpace(flags refa.Flags) ...`; `func ToUnicodeSet(regex.Node, refa.Flags) *refa.UnicodeSet` | `Chars.*`, `toUnicodeSet` |
| `func HasSomeAncestor(node regex.Node, condition func(regex.Node) bool) bool`; `func HasSomeAncestorNode(node, ancestor regex.Node) bool`; `func HasSomeDescendant(node regex.Node, condition func(regex.Node) bool) bool`; `func GetClosestAncestor(a, b regex.Node) regex.Node`; `func GetEffectiveMaximumRepetition(regex.Node) float64` | `hasSomeAncestor`, `hasSomeDescendant`, `getClosestAncestor`, `getEffectiveMaximumRepetition` |
| `func IsZeroLength(regex.Node, refa.Flags) bool`; `func IsEmptyBackreference(*regex.Backreference, refa.Flags) bool`; `func IsStrictBackreference(*regex.Backreference) bool`; `func ResolvedGroup(*regex.Backreference) *regex.CapturingGroup`; `type LengthRange struct{ Min, Max float64 }` | `isZeroLength`, `isEmptyBackreference`, `isStrictBackreference`, `backreference.resolved`, `LengthRange` |

## 10. TS helper symbols NOT ported (implement locally if you need them)

- **ast.ts:**
  - Types: `Node`, `LoopLike`, `StringLiteral`; the constant `functionLike` (internal only, as the ancestor boundary).
  - Function-kind predicates: `isFunctionExpression`, `isFunctionDeclaration`, `isArrowFunctionExpression`, `isCallResult`, `isTypeOnlyImportDeclaration`, `isThrowStatement`.
  - Member and call helpers: `isLogicalExpression(node)` (`sonar.IsLogicalExpression` is equivalent), `isTypeScriptExpressionWrapper`, `isInOptionalChain`, `isFunctionCall`, `isModuleExports`.
  - Literal and value helpers: `isLoopLike`, `isNullLiteral`, `isFalseLiteral`.
  - Resolution helpers: `resolveSingleWriteExpression`, `collectReferences`, `flattenArgs`, `resolveLocalHelper`, `checkSensitiveCall`.
  - Other: `hasStringFirstArgument`, `isBooleanLiteral`, `isThisExpression`, `isProperty`, `isUnresolved` (also in package `aws`, unexported), `hasTypePredicateReturn`.
- **ancestor.ts:** `localAncestorsChain` (internal only), `getNodeParent` (use `sonar.ESTreeParent`).
- **type.ts:**
  - `UTILITY_TYPES`, `isFunction`, `isUnion`, `isUndefinedOrNull`, `isContextualTypeThenable`.
  - `isThenableOrVoidUnion`, `isThenableOrGuardUnion`, `areMutuallyAssignableTypes`, `areSameTypeDeclarations`, `isGenericType`, `getSymbolAtLocation`.
  - `isArrayLikeType`, `isStringArray`, `isNumberArray`, `isBigIntArray`, `isBooleanArray`.
  - `isNullOrUndefinedType`, `isObjectType`, `typeHasMethod`, `isIterable`, `getFunctionParameterCount`.
- **location.ts:** `LocationHolder`, `EncodedMessage`, `encodeContents` (sonar-runtime), `getFirstTokenAfter`, `getFirstToken` (use the scanner).
- **parser-services.ts:** `getTypeScriptDiagnosticLocation`.
- **module.ts:** `getImportDeclarations`, `isGlobalShadowed`, `clearFileCaches`, `reduceToIdentifier` (internal).
- **module-ts.ts:** `importsModuleTS`.
- **collection.ts:** `collectionConstructor`, `writingMethods`, `sortLike`, `copyingSortLike`, `flatMap`.
- **reaching-definitions.ts:** `Values`, `reachingDefinitions`, `ReachingDefinitions`, `resolveAssignedValues`.
- **generate-meta.ts:** `SonarMeta`, `generateMeta`. Replace them with per-rule `rule.RuleMessage` values (section 5).
- **dependency-manifests/\*:** everything except the name lookup behind `GetDependenciesSanitizePaths`. That excludes versions, React/Vue/TypeScript/Node signals, module type, Deno, pnpm catalogs and workspaces.
- **Not touched at all:** `regex/*`, `assertions*.ts`, `expect-call-chain.ts`, `testing/mocha-style-test-frameworks.ts`. They are ported in `sonar/regex` and `sonar/testing`; every core symbol they import is in section 9.

## 11. Riskiest divergences (details in each file's DIVERGENCES)

1. **Globals.** Builtins come from the checker (`.d.ts`-only declarations), not from ESLint's environment list. This affects `GetFullyQualifiedName` on globals (`window.x`, `process.env`, `require`) and global lookups.
2. **Value references only.** Type references are not recorded, so `variable.References` lacks the type-position uses that typescript-eslint has.
3. **Module mode.** Files are always analysed as ES modules: top-level declarations sit in the module scope, and there are no sloppy implicit globals.
4. **Single method node.** `IsFunctionNode`, the local-ancestor boundary, `:function` listeners and `GetScope` treat a method, accessor or constructor as its ESTree `FunctionExpression`. `ESTreeParent` of a method is the class or object literal, not a `MethodDefinition` or `Property`.
5. **`ChildrenOf` is TS-shaped.** Recursive "contains X" searches are equivalent, but child counts and positions are not.
6. **`GetTypeAsString`** uses typescript-go's `TypeToString` (TS 7 formatting).
7. **Dependencies** come from `package.json` names only (no Deno, no inline `npm:` imports). The top directory comes from the process cwd and `.git`.
