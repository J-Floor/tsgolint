package no_backend_id_access

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
	"github.com/typescript-eslint/tsgolint/internal/rules/restricted_syntax_fixtures"
)

func TestNoBackendIDAccessRule(t *testing.T) {
	t.Parallel()
	valid, invalid := restricted_syntax_fixtures.ForFamily(restricted_syntax_fixtures.BackendID)
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &NoBackendIDAccessRule, valid, invalid)
}
