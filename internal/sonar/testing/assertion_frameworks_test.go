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
// Go translation of SonarJS packages/analysis/tests/jsts/rules/helpers/assertion-frameworks.test.ts
// (master @ 7d097df4) with fixtures/assertion-frameworks.js, plus Go-only tests for
// the profile helpers and the per-framework ESTree detectors without a TS helper
// test (chai, sinon, node assert, global expect, AWS CDK, supertest) and for the
// ported cypress.test.ts / uvu.test.ts `isAssertion` suites.
//
// DIVERGENCES:
//   - Every case runs with the shared avaFiles manifest: dependencies.go caches the
//     manifest per directory, so one manifest must serve all tests of the package.
//   - hasAssertionEvidenceSource runs from an ImportDeclaration listener (every case
//     has an import) because the harness has no SourceFile listener.
//   - The TS cases run through ESLint's Linter; Go runs them as file.ts through the
//     throw-away rule of helpers_test.go. The expected values (call source texts) are
//     unchanged.
//   - 'applies all-frameworks overrides only to the framework they name' (TS) is not
//     ported: AllAssertionFrameworks has no overrides (see assertion_frameworks.go).
//   - cypress.test.ts builds fake ESTree nodes; the Go cases use the equivalent source
//     text (`cy.get().should()`, `cy?.get().should()` for the ChainExpression case,
//     `cy.get()[should]()` for the computed member). Its isTSAssertion cases are not
//     ported (isTSAssertion is not ported).
//   - The uvu 'node:assert/strict' case checks that the module is not uvu/assert.
//   - The fixture imports `node:assert`, whose FQN root is `assert`.

package sonartesting

import (
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

const assertionFrameworksFixture = `
import assert from 'node:assert';
import { Template } from 'aws-cdk-lib/assertions';

assert.equal(actual, expected);
Template.fromStack(stack).hasResourceProperties('AWS::S3::Bucket', {});
`

func detectedAssertions(t *testing.T, code string, profile AssertionEvidenceProfile) []string {
	t.Helper()
	return collectCalls(t, code, avaFiles, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		if IsAssertionEvidence(ctx, node, profile, nil) {
			return nodeText(ctx, node), true
		}
		return "", false
	})
}

func hasEvidenceSource(t *testing.T, code string, profile AssertionEvidenceProfile) bool {
	t.Helper()
	results := collect(t, code, avaFiles, []ast.Kind{ast.KindImportDeclaration}, func() visitFunc {
		return func(ctx rule.RuleContext, _ *ast.Node) (string, bool) {
			if HasAssertionEvidenceSource(ctx, profile) {
				return "yes", true
			}
			return "no", true
		}
	})
	return len(results) > 0 && results[0] == "yes"
}

var (
	awsCdkProfile     = AssertionEvidenceProfile{AssertionFrameworkAwsCdk: {}}
	nodeAssertProfile = AssertionEvidenceProfile{AssertionFrameworkNodeAssert: {}}
	chaiProfile       = AssertionEvidenceProfile{AssertionFrameworkChai: {}}
	emptyProfile      = AssertionEvidenceProfile{}
)

func TestAssertionFrameworkProfiles(t *testing.T) {
	t.Run("only exposes assertion evidence selected by the profile", func(t *testing.T) {
		assertResults(t, detectedAssertions(t, assertionFrameworksFixture, awsCdkProfile),
			[]string{"Template.fromStack(stack).hasResourceProperties('AWS::S3::Bucket', {})"})
		assertResults(t, detectedAssertions(t, assertionFrameworksFixture, nodeAssertProfile),
			[]string{"assert.equal(actual, expected)"})
		assertResults(t, detectedAssertions(t, assertionFrameworksFixture, emptyProfile), nil)
	})
	t.Run("covers every catalog framework in the all-frameworks profile", func(t *testing.T) {
		// The fixture imports two unrelated frameworks, so a profile built from the
		// catalog must see both without either being named at this call site.
		assertResults(t, detectedAssertions(t, assertionFrameworksFixture, AllAssertionFrameworks()), []string{
			"assert.equal(actual, expected)",
			"Template.fromStack(stack).hasResourceProperties('AWS::S3::Bucket', {})",
		})
		if !hasEvidenceSource(t, assertionFrameworksFixture, AllAssertionFrameworks()) {
			t.Error("all-frameworks profile: want an evidence source")
		}
	})
	t.Run("only treats selected framework modules as assertion evidence sources", func(t *testing.T) {
		for _, c := range []struct {
			name    string
			profile AssertionEvidenceProfile
			want    bool
		}{
			{"aws cdk", awsCdkProfile, true},
			{"node assert", nodeAssertProfile, true},
			{"chai", chaiProfile, false},
			{"empty", emptyProfile, false},
		} {
			if got := hasEvidenceSource(t, assertionFrameworksFixture, c.profile); got != c.want {
				t.Errorf("%s: got %v, want %v", c.name, got, c.want)
			}
		}
	})
	t.Run("the catalog has one entry per framework key", func(t *testing.T) {
		if got := len(AllAssertionFrameworks()); got != 12 {
			t.Errorf("got %d frameworks, want 12", got)
		}
	})
}

// detectedByCallsAndMembers is the `detectedAssertions` of uvu.test.ts: the detector
// runs on every call and member expression, so a helper that answered on non-call
// nodes would show up as a duplicate.
func detectedByCallsAndMembers(t *testing.T, code string, detector func(ctx rule.RuleContext, node *ast.Node) bool) []string {
	t.Helper()
	return collect(t, code, avaFiles,
		[]ast.Kind{ast.KindCallExpression, ast.KindPropertyAccessExpression, ast.KindElementAccessExpression},
		func() visitFunc {
			return func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
				if detector(ctx, node) {
					return nodeText(ctx, node), true
				}
				return "", false
			}
		})
}

func TestUvuIsAssertion(t *testing.T) {
	detected := func(code string) []string { return detectedByCallsAndMembers(t, code, UvuIsAssertion) }
	t.Run("recognizes the documented uvu/assert API", func(t *testing.T) {
		assertResults(t, detected(`
        import assert from 'uvu/assert';
        assert.ok(value);
        assert.is(actual, expected);
        assert.equal(actual, expected);
        assert.type(actual, 'string');
        assert.instance(actual, Constructor);
        assert.match(actual, /pattern/);
        assert.snapshot(actual, expected);
        assert.fixture(actual, expected);
        assert.throws(fn);
        assert.unreachable('unexpected');
        assert.is.not(actual, expected);
        assert.not(value);
        assert.not.ok(value);
        assert.not.equal(actual, expected);
        assert.not.type(actual, 'string');
        assert.not.instance(actual, Constructor);
        assert.not.match(actual, /pattern/);
        assert.not.snapshot(actual, expected);
        assert.not.fixture(actual, expected);
        assert.not.throws(fn);
      `), []string{
			"assert.ok(value)",
			"assert.is(actual, expected)",
			"assert.equal(actual, expected)",
			"assert.type(actual, 'string')",
			"assert.instance(actual, Constructor)",
			"assert.match(actual, /pattern/)",
			"assert.snapshot(actual, expected)",
			"assert.fixture(actual, expected)",
			"assert.throws(fn)",
			"assert.unreachable('unexpected')",
			"assert.is.not(actual, expected)",
			"assert.not(value)",
			"assert.not.ok(value)",
			"assert.not.equal(actual, expected)",
			"assert.not.type(actual, 'string')",
			"assert.not.instance(actual, Constructor)",
			"assert.not.match(actual, /pattern/)",
			"assert.not.snapshot(actual, expected)",
			"assert.not.fixture(actual, expected)",
			"assert.not.throws(fn)",
		})
	})
	t.Run("recognizes namespace and CommonJS imports of uvu/assert", func(t *testing.T) {
		assertResults(t, detected(`
        import * as assert from 'uvu/assert';
        assert.is(actual, expected);
      `), []string{"assert.is(actual, expected)"})
		assertResults(t, detected(`
        const assert = require('uvu/assert');
        assert.is(actual, expected);
      `), []string{"assert.is(actual, expected)"})
		assertResults(t, detected(`
        const { is } = require('uvu/assert');
        is(actual, expected);
      `), []string{"is(actual, expected)"})
	})
	t.Run("rejects members outside the documented API", func(t *testing.T) {
		assertResults(t, detected(`
        import assert from 'uvu/assert';
        assert('ready');
        assert.custom('ready');
        assert.equal.custom(actual, expected);
        assert.is.deep(actual, expected);
        assert.is.not.deep(actual, expected);
        assert.not.is(actual, expected);
        assert.not.not(value);
        assert.not.unreachable('unexpected');
        assert.not.custom(value);
        assert.Assertion({});
      `), nil)
	})
	t.Run("rejects assert objects that do not come from uvu/assert", func(t *testing.T) {
		assertResults(t, detected(`
        import assert from 'node:assert/strict';
        assert.is(actual, expected);
      `), nil)
		assertResults(t, detected(`
        const assert = { is: () => {} };
        assert.is(actual, expected);
      `), nil)
	})
}

func TestCypressIsAssertion(t *testing.T) {
	detected := func(code string) []string {
		return collect(t, code, avaFiles,
			[]ast.Kind{ast.KindCallExpression, ast.KindIdentifier},
			func() visitFunc {
				return func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
					if CypressIsAssertion(ctx, node) {
						return nodeText(ctx, node), true
					}
					return "", false
				}
			})
	}
	t.Run("should recognize Cypress assertions", func(t *testing.T) {
		assertResults(t, detected(`cy.get('a').should('be.visible')`), []string{"cy.get('a').should('be.visible')"})
		assertResults(t, detected(`cy.get('a').should('x').and('y')`),
			[]string{"cy.get('a').should('x').and('y')", "cy.get('a').should('x')"})
		assertResults(t, detected(`cy?.get('a').should('x')`), []string{"cy?.get('a').should('x')"})
	})
	t.Run("should not recognize other calls as Cypress assertions", func(t *testing.T) {
		assertResults(t, detected(`cy`), nil)
		assertResults(t, detected(`cy.get('a')[should]('x')`), nil)
		assertResults(t, detected(`cy.get('a').click()`), nil)
		assertResults(t, detected(`foo.get('a').should('x')`), nil)
	})
	t.Run("follows stable local aliases and simple factories (Go-only)", func(t *testing.T) {
		assertResults(t, detected(`
const el = cy.get('a');
el.should('x');
function pick() { return cy.get('b'); }
pick().should('y');
async function apick() { return cy.get('b'); }
apick().should('z');
let mutable = cy.get('c');
mutable = other;
mutable.should('w');
`), []string{"el.should('x')", "pick().should('y')"})
	})
	t.Run("a shadowed cy is not the global (Go-only)", func(t *testing.T) {
		assertResults(t, detected(`
const cy = makeCy();
const el = cy.get('a');
el.should('x');
`), nil)
	})
}

func TestChaiSinonDetectors(t *testing.T) {
	t.Run("chai (Go-only)", func(t *testing.T) {
		assertResults(t, detectedByCallsAndMembers(t, `
import chai from 'chai';
chai.assert.equal(a, b);
chai.expect(a).to.equal(b);
a.should.equal(b);
other.assert.equal(a, b);
`, ChaiIsAssertion), []string{
			"chai.assert.equal(a, b)",
			"chai.expect(a)",
			"a.should",
		})
	})
	t.Run("sinon (Go-only)", func(t *testing.T) {
		assertResults(t, detectedByCallsAndMembers(t, `
import sinon from 'sinon';
sinon.assert.calledOnce(spy);
sinon.assert.deep.equal(a, b);
sinon.stub();
`, SinonIsAssertion), []string{"sinon.assert.calledOnce(spy)"})
	})
}

func TestNodeAssertAndGlobalExpect(t *testing.T) {
	t.Run("node assert needs the import (Go-only)", func(t *testing.T) {
		detector := func(ctx rule.RuleContext, node *ast.Node) bool { return IsNodeAssertAssertion(ctx, node) }
		assertResults(t, detectedByCallsAndMembers(t, `
import assert from 'node:assert/strict';
assert(x);
assert.equal(a, b);
other.equal(a, b);
`, detector), []string{"assert(x)", "assert.equal(a, b)"})
		assertResults(t, detectedByCallsAndMembers(t, `
assert.equal(a, b);
`, detector), nil)
	})
	t.Run("global expect (Go-only)", func(t *testing.T) {
		detector := func(ctx rule.RuleContext, node *ast.Node) bool {
			return isCallNode(node) && IsGlobalExpectAssertion(ctx, node)
		}
		assertResults(t, detectedByCallsAndMembers(t, `
expect(a).toBe(b);
expect(a).not.toBe(b);
expectObservable(a).toBe(b);
expectation(a).toBe(b);
expect(a);
foo.toBe(b);
`, detector), []string{"expect(a).toBe(b)", "expect(a).not.toBe(b)", "expectObservable(a).toBe(b)"})
	})
	t.Run("global expect through Playwright's expect (Go-only)", func(t *testing.T) {
		detector := func(ctx rule.RuleContext, node *ast.Node) bool {
			return isCallNode(node) && IsGlobalExpectAssertion(ctx, node)
		}
		assertResults(t, detectedByCallsAndMembers(t, `
import { expect as check } from '@playwright/test';
check(a).toBe(b);
`, detector), []string{"check(a).toBe(b)"})
	})
}

func TestAwsCdkIsAssertion(t *testing.T) {
	detector := func(ctx rule.RuleContext, node *ast.Node) bool { return AwsCdkIsAssertion(ctx, node) }
	assertResults(t, detectedByCallsAndMembers(t, `
import { Template, Annotations, Tags } from 'aws-cdk-lib/assertions';
const t = Template.fromStack(stack);
Template.fromJSON(json).resourceCountIs('x', 1);
Annotations.fromStack(stack).hasError('x', 'y');
Tags.fromStack(stack).hasValues({});
Tags.fromStack(stack).hasError({});
Template.fromStack(stack).toJSON();
`, detector), []string{
		"Template.fromJSON(json).resourceCountIs('x', 1)",
		"Annotations.fromStack(stack).hasError('x', 'y')",
		"Tags.fromStack(stack).hasValues({})",
	})
}

func TestSupertestIsAssertion(t *testing.T) {
	detected := func(code string) []string {
		return collectCalls(t, code, avaFiles, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
			if SupertestIsAssertion(ctx, node) {
				return nodeText(ctx, node), true
			}
			return "", false
		})
	}
	t.Run("a chain rooted at the supertest import (Go-only)", func(t *testing.T) {
		assertResults(t, detected(`
import request from 'supertest';
request(app).get('/').expect(200);
`), []string{"request(app).get('/').expect(200)"})
	})
	t.Run("a request built by a local helper (Go-only)", func(t *testing.T) {
		assertResults(t, detected(`
import request from 'supertest';
const http = () => request(app);
http().get('/').expect(200);
`), []string{"http().get('/').expect(200)"})
		assertResults(t, detected(`
import { agent } from 'supertest';
const http = () => agent(app);
http().get('/').expect(200);
`), []string{"http().get('/').expect(200)"})
	})
	t.Run("a helper that is not supertest is not an assertion (Go-only)", func(t *testing.T) {
		assertResults(t, detected(`
const request = (a) => a;
const http = () => request(app);
http().get('/').expect(200);
`), nil)
	})
	t.Run("an assertion helper called with a real request (Go-only)", func(t *testing.T) {
		assertResults(t, detected(`
import request from 'supertest';
const check = (r) => r.expect(200);
check(request(app).get('/'));
`), []string{"check(request(app).get('/'))"})
		assertResults(t, detected(`
import request from 'supertest';
const check = (r) => r.expect(200);
check(fake);
`), nil)
	})
	t.Run("a reassigned supertest import binding is rejected (Go-only)", func(t *testing.T) {
		assertResults(t, detected(`
const request = require('supertest');
const http = () => request(app);
http().get('/').expect(200);
`), []string{"http().get('/').expect(200)"})
		assertResults(t, detected(`
let request = require('supertest');
request = other;
const http = () => request(app);
http().get('/').expect(200);
`), nil)
	})
}
