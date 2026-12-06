package main

import (
	"github.com/typescript-eslint/tsgolint/internal/rules/must_use_result"
)

// J-OS rules, kept out of main.go so upstream merges never conflict.
// Same pattern as sonar_rules.go.
func init() {
	allRules = append(allRules, must_use_result.MustUseResultRule)
	allRulesByName[must_use_result.MustUseResultRule.Name] = must_use_result.MustUseResultRule
}
