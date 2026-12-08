package main

import (
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/ambient_in_dts"
	"github.com/typescript-eslint/tsgolint/internal/rules/must_use_result"
	"github.com/typescript-eslint/tsgolint/internal/rules/no_collect_in_mutation"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_components_return_once"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_no_destructure"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_no_innerhtml"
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
	}
	for _, r := range josRules {
		allRules = append(allRules, r)
		allRulesByName[r.Name] = r
	}
}
