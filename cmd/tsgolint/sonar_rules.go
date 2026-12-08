package main

import (
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/arguments_order"
	"github.com/typescript-eslint/tsgolint/internal/rules/array_callback_without_return"
	"github.com/typescript-eslint/tsgolint/internal/rules/disabled_resource_integrity"
	"github.com/typescript-eslint/tsgolint/internal/rules/existing_groups"
	"github.com/typescript-eslint/tsgolint/internal/rules/function_return_type"
	"github.com/typescript-eslint/tsgolint/internal/rules/index_of_compare_to_positive_number"
	"github.com/typescript-eslint/tsgolint/internal/rules/jsx_no_leaked_render"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_async_constructor"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_collection_size_mischeck"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_hardcoded_ip"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_ignored_return"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_in_misuse"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_incompatible_assertion_types"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_inverted_boolean_check"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_redundant_optional"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_selector_parameter"
	"github.com/typescript-eslint/tsgolint/internal/rules/post_message"
	"github.com/typescript-eslint/tsgolint/internal/rules/prefer_single_boolean_return"
	"github.com/typescript-eslint/tsgolint/internal/rules/prefer_while"
	"github.com/typescript-eslint/tsgolint/internal/rules/public_static_readonly"
	"github.com/typescript-eslint/tsgolint/internal/rules/publicly_writable_directories"
	"github.com/typescript-eslint/tsgolint/internal/rules/reduce_initial_value"
	"github.com/typescript-eslint/tsgolint/internal/rules/sql_queries"
	"github.com/typescript-eslint/tsgolint/internal/rules/synchronous_exception_assertions"
	"github.com/typescript-eslint/tsgolint/internal/rules/unused_named_groups"
	"github.com/typescript-eslint/tsgolint/internal/rules/use_type_alias"
)

// Go translations of 26 type-aware SonarJS rules (SonarJS master @ 7d097df4),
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
	// typed, no native cover
	array_callback_without_return.ArrayCallbackWithoutReturnRule,           // S3796
	index_of_compare_to_positive_number.IndexOfCompareToPositiveNumberRule, // S2692
	no_async_constructor.NoAsyncConstructorRule,                            // S7059
	// real bug class
	no_collection_size_mischeck.NoCollectionSizeMischeckRule, // S3981
	// security guards
	sql_queries.SqlQueriesRule,                                    // S2077
	disabled_resource_integrity.DisabledResourceIntegrityRule,     // S5725
	post_message.PostMessageRule,                                  // S2819
	publicly_writable_directories.PubliclyWritableDirectoriesRule, // S5443
	no_hardcoded_ip.NoHardcodedIpRule,                             // S1313
	// style
	no_selector_parameter.NoSelectorParameterRule,              // S2301
	no_redundant_optional.NoRedundantOptionalRule,              // S4782
	function_return_type.FunctionReturnTypeRule,                // S3800
	no_inverted_boolean_check.NoInvertedBooleanCheckRule,       // S1940
	prefer_single_boolean_return.PreferSingleBooleanReturnRule, // S1126
	prefer_while.PreferWhileRule,                               // S1264
	public_static_readonly.PublicStaticReadonlyRule,            // S1444
	use_type_alias.UseTypeAliasRule,                            // S4323
}

func init() {
	for _, r := range sonarRules {
		allRules = append(allRules, r)
		allRulesByName[r.Name] = r
	}
}
