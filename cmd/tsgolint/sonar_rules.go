package main

import (
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/arguments_order"
	"github.com/typescript-eslint/tsgolint/internal/rules/disabled_resource_integrity"
	"github.com/typescript-eslint/tsgolint/internal/rules/existing_groups"
	"github.com/typescript-eslint/tsgolint/internal/rules/function_return_type"
	"github.com/typescript-eslint/tsgolint/internal/rules/jsx_no_leaked_render"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_ignored_return"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_in_misuse"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_incompatible_assertion_types"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_redundant_optional"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_selector_parameter"
	"github.com/typescript-eslint/tsgolint/internal/rules/post_message"
	"github.com/typescript-eslint/tsgolint/internal/rules/reduce_initial_value"
	"github.com/typescript-eslint/tsgolint/internal/rules/sql_queries"
	"github.com/typescript-eslint/tsgolint/internal/rules/synchronous_exception_assertions"
	"github.com/typescript-eslint/tsgolint/internal/rules/unused_named_groups"
)

// Go translations of 15 type-aware SonarJS rules (SonarJS master @ 7d097df4),
// kept out of main.go so upstream merges never conflict. Same pattern as
// jos_rules.go.
var sonarRules = []rule.Rule{
	// core
	no_ignored_return.NoIgnoredReturnRule,                               // S2201
	arguments_order.ArgumentsOrderRule,                                  // S2234
	no_in_misuse.NoInMisuseRule,                                         // S4619
	existing_groups.ExistingGroupsRule,                                  // S6328
	unused_named_groups.UnusedNamedGroupsRule,                           // S5860
	reduce_initial_value.ReduceInitialValueRule,                         // S6959
	jsx_no_leaked_render.JsxNoLeakedRenderRule,                          // S6439
	synchronous_exception_assertions.SynchronousExceptionAssertionsRule, // S9072
	no_incompatible_assertion_types.NoIncompatibleAssertionTypesRule,    // S5845
	// security guards
	sql_queries.SqlQueriesRule,                                // S2077
	disabled_resource_integrity.DisabledResourceIntegrityRule, // S5725
	post_message.PostMessageRule,                              // S2819
	// style
	no_selector_parameter.NoSelectorParameterRule, // S2301
	no_redundant_optional.NoRedundantOptionalRule, // S4782
	function_return_type.FunctionReturnTypeRule,   // S3800
}

func init() {
	for _, r := range sonarRules {
		allRules = append(allRules, r)
		allRulesByName[r.Name] = r
	}
}
