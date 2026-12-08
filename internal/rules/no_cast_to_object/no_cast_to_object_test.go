package no_cast_to_object

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
	"github.com/typescript-eslint/tsgolint/internal/rules/restricted_syntax_fixtures"
)

func TestNoCastToObjectRule(t *testing.T) {
	t.Parallel()
	valid, invalid := restricted_syntax_fixtures.ForFamily(restricted_syntax_fixtures.CastToObject)
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &NoCastToObjectRule, valid, invalid)
}
