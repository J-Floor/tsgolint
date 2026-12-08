// SonarQube JavaScript Plugin
// Copyright (C) SonarSource Sàrl
// mailto:info AT sonarsource DOT com
//
// You can redistribute and/or modify this program under the terms of
// the Sonar Source-Available License Version 1, as published by SonarSource Sàrl.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
// See the Sonar Source-Available License for more details.
//
// You should have received a copy of the Sonar Source-Available License
// along with this program; if not, see https://sonarsource.com/license/ssal/
//
// Go-only tests of the exported Analyse API (the behaviour against the real library
// is covered by oracle_test.go).
//
// DIVERGENCES:
//   - none; these tests have no TS counterpart.

package scslre

import (
	"errors"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/sonar/scslre/refa"
)

func TestAnalyseReports(t *testing.T) {
	for _, c := range []struct {
		literal     string
		options     Options
		types       []string
		exponential []bool
	}{
		{`/a+b/`, Options{}, []string{TypeMove}, []bool{false}},
		{`/(a+)+$/`, Options{}, []string{TypeSelf, TypeMove, TypeMove}, []bool{true, false, false}},
		{`/a|b|c/`, Options{}, nil, nil},
		{`/\w+/`, Options{}, nil, nil},
		{`/\w+/`, Options{AssumeRejectingSuffix: true}, []string{TypeMove}, []bool{false}},
		{`/#a+b/y`, Options{}, nil, nil}, // sticky: no Move reports
	} {
		result, err := analyseLiteral(t, c.literal, c.options)
		if err != nil {
			t.Errorf("%s: %v", c.literal, err)
			continue
		}
		if len(result.Reports) != len(c.types) {
			t.Errorf("%s: %d reports, want %d", c.literal, len(result.Reports), len(c.types))
			continue
		}
		for i, r := range result.Reports {
			if r.Type != c.types[i] || r.Exponential != c.exponential[i] {
				t.Errorf("%s report %d: %s/%v, want %s/%v", c.literal, i, r.Type, r.Exponential, c.types[i], c.exponential[i])
			}
		}
	}
}

func TestAnalyseErrors(t *testing.T) {
	// Properties regexpp accepts but refa does not know: TS throws, the rules skip the regex.
	_, err := analyseLiteral(t, `/\p{EMod}+/u`, Options{})
	var jsErr *refa.JSError
	if !errors.As(err, &jsErr) || jsErr.Unsupported {
		t.Errorf(`\p{EMod}: error %v, want a thrown error`, err)
	}
	// Ambiguous backreferences throw in regexp-ast-analysis.
	_, err = analyseLiteral(t, `/(?:(?<a>x)|(?<a>y))\k<a>/`, Options{})
	if !errors.As(err, &jsErr) {
		t.Errorf("ambiguous backreference: error %v, want a thrown error", err)
	}
	// v-flag string sets are the documented subset limit.
	for _, literal := range []string{`/\p{RGI_Emoji}+x/v`, `/[\q{ab|c}]+c/v`, `/[\q{}]/v`} {
		result, err := analyseLiteral(t, literal, Options{})
		if err != ErrUnsupportedStrings || result != nil {
			t.Errorf("%s: %v, %v; want ErrUnsupportedStrings", literal, result, err)
		}
	}
	// \q alternatives of one character are plain characters and analysed.
	if _, err := analyseLiteral(t, `/[\q{a|b}]+a/v`, Options{}); err != nil {
		t.Errorf(`single-character \q{...}: %v`, err)
	}
}
