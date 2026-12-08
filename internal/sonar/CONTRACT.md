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

## 10. TS helper symbols NOT ported (implement locally if you need them)

- **ast.ts:**
  - Types: `Node`, `LoopLike`, `StringLiteral`; the constant `functionLike` (internal only, as the ancestor boundary).
  - Function-kind predicates: `isFunctionExpression`, `isFunctionDeclaration`, `isArrowFunctionExpression`, `isCallResult`, `isTypeOnlyImportDeclaration`, `getProgramStatements`, `isThrowStatement`.
  - Member and call helpers: `isLogicalExpression(node)` (`sonar.IsLogicalExpression` is equivalent), `isTypeScriptExpressionWrapper`, `isInOptionalChain`, `isRequireModule`, `isFunctionCall`, `isModuleExports`.
  - Literal and value helpers: `isLoopLike`, `isOnEnclosingTemplateDelimiterLine`, `isNullLiteral`, `isFalseLiteral`, `isUndefined`, `isElementWrite`, `isReferenceTo`.
  - Resolution helpers: `resolveSingleWriteExpression`, `collectReferences`, `flattenArgs`, `getPropertyWithValue`, `getProperty`, `resolveLocalHelper`, `getReturnedExpression`, `checkSensitiveCall`.
  - Other: `hasStringFirstArgument`, `isBooleanLiteral`, `isNumberLiteral`, `cookTemplateLiteral`, `getStaticExpressionValue`, `isThisExpression`, `isProperty`, `isUnresolved`, `hasTypePredicateReturn`.
- **ancestor.ts:** `findFirstMatchingAncestor`, `localAncestorsChain` / `ancestorsChain` (internal only), `getNodeParent` (use `sonar.ESTreeParent`).
- **type.ts:**
  - `UTILITY_TYPES`, `isFunction`, `isUnion`, `isUndefinedOrNull`, `isContextualTypeThenable`.
  - `isThenableOrVoidUnion`, `isThenableOrGuardUnion`, `areMutuallyAssignableTypes`, `areSameTypeDeclarations`, `isGenericType`, `getSymbolAtLocation`.
  - `isArrayLikeType`, `isStringArray`, `isNumberArray`, `isBigIntArray`, `isBooleanArray`, `isTypeAlias`.
  - `isNullOrUndefinedType`, `isObjectType`, `typeHasMethod`, `isIterable`, `getFunctionParameterCount`.
- **location.ts:** `LocationHolder`, `EncodedMessage`, `encodeContents` (sonar-runtime), `getFirstTokenAfter`, `getFirstToken` (use the scanner).
- **parser-services.ts:** `getTypeScriptDiagnosticLocation`.
- **module.ts:** `getImportDeclarations`, `isGlobalShadowed`, `clearFileCaches`, `getCurrentFileImports` (internal), `getCurrentFileModuleReferences`, `isRequire` (internal), `reduceToIdentifier` (internal).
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
