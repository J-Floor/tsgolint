package restricted_syntax_fixtures

import "github.com/typescript-eslint/tsgolint/internal/rule_tester"

// ForFamily splits Cases for one port: a case with no hit of that family is
// valid, and a case with one is invalid, with exactly those hits as errors.
// Every other family's hits are therefore expected to be silent.
func ForFamily(family string) ([]rule_tester.ValidTestCase, []rule_tester.InvalidTestCase) {
	var valid []rule_tester.ValidTestCase
	var invalid []rule_tester.InvalidTestCase
	for _, c := range Cases {
		var errs []rule_tester.InvalidTestCaseError
		for _, h := range c.Hits {
			if h.Family == family {
				errs = append(errs, rule_tester.InvalidTestCaseError{MessageId: family, Line: h.Line, Column: h.Column})
			}
		}
		if len(errs) == 0 {
			valid = append(valid, rule_tester.ValidTestCase{Code: c.Code, FileName: c.FileName})
			continue
		}
		invalid = append(invalid, rule_tester.InvalidTestCase{Code: c.Code, FileName: c.FileName, Errors: errs})
	}
	return valid, invalid
}
