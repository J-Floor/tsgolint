package main

import (
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/ambient_in_dts"
	"github.com/typescript-eslint/tsgolint/internal/rules/boundaries_dependencies"
	"github.com/typescript-eslint/tsgolint/internal/rules/boundaries_no_unknown_files"
	"github.com/typescript-eslint/tsgolint/internal/rules/compat"
	"github.com/typescript-eslint/tsgolint/internal/rules/disable_enable_pair"
	"github.com/typescript-eslint/tsgolint/internal/rules/gated_endpoints"
	"github.com/typescript-eslint/tsgolint/internal/rules/must_use_result"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_backend_id_access"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_cast_to_object"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_client_transactions"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_collect_in_mutation"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_data_morph_attribute"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_domain_decisions"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_inline_style"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_promise_reject"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_throw"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_try"
	"github.com/typescript-eslint/tsgolint/internal/rules/require_disable_reason"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_components_return_once"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_no_destructure"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_no_innerhtml"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_prefer_for"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_prefer_show"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_reactivity"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_validate_jsx_nesting"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_consistent_boolean_name"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_name_replacements"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_no_break_in_nested_loop"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_no_declarations_before_early_exit"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_no_unreadable_for_of_expression"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_prefer_combined_guards"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_prefer_early_return"
)

// J-OS rules, kept out of main.go so upstream merges never conflict.
// Same pattern as sonar_rules.go.
func init() {
	josRules := []rule.Rule{
		must_use_result.MustUseResultRule,
		no_collect_in_mutation.NoCollectInMutationRule,
		ambient_in_dts.AmbientInDtsRule,
		solid_no_innerhtml.SolidNoInnerhtmlRule,
		solid_no_destructure.SolidNoDestructureRule,
		solid_components_return_once.SolidComponentsReturnOnceRule,
		require_disable_reason.RequireDisableReasonRule,
		solid_prefer_for.SolidPreferForRule,
		solid_prefer_show.SolidPreferShowRule,
		solid_reactivity.SolidReactivityRule,
		no_inline_style.NoInlineStyleRule,
		no_cast_to_object.NoCastToObjectRule,
		no_try.NoTryRule,
		no_throw.NoThrowRule,
		no_promise_reject.NoPromiseRejectRule,
		no_data_morph_attribute.NoDataMorphAttributeRule,
		no_backend_id_access.NoBackendIDAccessRule,
		boundaries_dependencies.BoundariesDependenciesRule,
		boundaries_no_unknown_files.BoundariesNoUnknownFilesRule,
		compat.CompatRule,
		disable_enable_pair.DisableEnablePairRule,
		unicorn_consistent_boolean_name.UnicornConsistentBooleanNameRule,
		gated_endpoints.GatedEndpointsRule,
		no_client_transactions.NoClientTransactionsRule,
		no_domain_decisions.NoDomainDecisionsRule,
		unicorn_name_replacements.UnicornNameReplacementsRule,
		unicorn_no_break_in_nested_loop.UnicornNoBreakInNestedLoopRule,
		unicorn_no_declarations_before_early_exit.UnicornNoDeclarationsBeforeEarlyExitRule,
		unicorn_no_unreadable_for_of_expression.UnicornNoUnreadableForOfExpressionRule,
		unicorn_prefer_combined_guards.UnicornPreferCombinedGuardsRule,
		unicorn_prefer_early_return.UnicornPreferEarlyReturnRule,
		solid_validate_jsx_nesting.SolidValidateJsxNestingRule,
	}
	for _, r := range josRules {
		allRules = append(allRules, r)
		allRulesByName[r.Name] = r
	}
}
