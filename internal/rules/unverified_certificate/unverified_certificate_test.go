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
// Go translation of SonarJS rules/S4830/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The SonarJS cases run without type information (DefaultParserRuleTester,
//     JavaScript); the Go cases run as TypeScript with type information.
//   - The three SonarJS `run` blocks ([https], [request], [tls]) are merged into
//     one Go test; each case keeps its SonarJS code verbatim.
//   - Secondary locations are not asserted by the Go rule tester (they are
//     written to the snapshot); they are kept as comments (line:column-endLine:endColumn,
//     1-based lines, 0-based columns, as in the SonarJS encoding).
//   - Cases with `errors: 1` have one {MessageId: "message"} entry without a line.
//   - Go-only invalid case: a parenthesised callee is reported on the unparenthesised
//     callee, as the ESTree callee range has no parentheses.
//   - The cases' explanatory comments are kept only where they are in the code.

package unverified_certificate

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestUnverifiedCertificateRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &UnverifiedCertificateRule, []rule_tester.ValidTestCase{
		// [https] valid
		{
			Code: `
    const https = require('https');

    var options = {
      hostname: 'self-signed.badssl.com',
      port: 443,
      path: '/',
      method: 'GET',
      secureOptions: constants.SSL_OP_NO_SSLv2 | constants.SSL_OP_NO_SSLv3 | constants.SSL_OP_NO_TLSv1,
      rejectUnauthorized: true 
    };
    
    var req = https.request(options, (res) => {
      console.log('statusCode:', res.statusCode);
      console.log('headers:', res.headers);
    
      res.on('data', (d) => {
        process.stdout.write(d);
      });
    }); // Compliant
          `,
		},
		// [https] valid
		{
			Code: `
    const https = require('https');

    var options = {
      hostname: 'self-signed.badssl.com',
      port: 443,
      path: '/',
      method: 'GET',
      secureOptions: constants.SSL_OP_NO_SSLv2 | constants.SSL_OP_NO_SSLv3 | constants.SSL_OP_NO_TLSv1
    };
    
    var req = https.request(options, (res) => {
      console.log('statusCode:', res.statusCode);
      console.log('headers:', res.headers);
    
      res.on('data', (d) => {
        process.stdout.write(d);
      });
    }); // Compliant
          `,
		},
		// [https] valid
		{
			Code: `
      const https = require('https');
      var req = https.request();
          `,
		},
		// [https] valid
		{
			Code: `
      const https = require('https');

      var options = getOptions();
      
      var req = https.request(options, (res) => {
        res.on('data', (d) => {
          process.stdout.write(d);
        });
      });
          `,
		},
		// [request] valid
		{
			Code: `
      const request = require('request');

      var socket = request.get({
        url: 'https://self-signed.badssl.com',
        secureProtocol: 'TLSv1_2_method',
        rejectUnauthorized: true
      }); // Compliant        
            `,
		},
		// [request] valid
		{
			Code: `
      const request = require('request');

      var socket = request.get({
        url: 'https://self-signed.badssl.com',
        secureProtocol: 'TLSv1_2_method'
        //rejectUnauthorized: true // by default is set to true
      }); // Compliant
            `,
		},
		// [tls] valid
		{
			Code: `
      var options = {
        rejectUnauthorized: true
      };
      
      var socket = tls.connect(443, "self-signed.badssl.com", options, () => {}); // Compliant
            `,
		},
	}, []rule_tester.InvalidTestCase{
		// [https] invalid
		{
			Code: `
    const https = require('https');
    const constants = require('constants');

    var options = {
      hostname: 'self-signed.badssl.com',
      port: 443,
      path: '/',
      method: 'GET',
      secureOptions: constants.SSL_OP_NO_SSLv2 | constants.SSL_OP_NO_SSLv3 | constants.SSL_OP_NO_TLSv1,
      rejectUnauthorized: false  // Noncompliant
    };

    var req = https.request(options, (res) => {
      res.on('data', (d) => {});
    }); // Noncompliant
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				// secondary: 5:18-12:5 (argument object), 11:6-11:31 "Set \"rejectUnauthorized\" to \"true\"."
				{MessageId: "message", Line: 14, Column: 15, EndLine: 14, EndColumn: 28},
			},
		},
		// [https] invalid
		{
			Code: `
    const https = require('node:https');
    const constants = require('node:constants');

    var options = {
      hostname: 'self-signed.badssl.com',
      port: 443,
      path: '/',
      method: 'GET',
      secureOptions: constants.SSL_OP_NO_SSLv2 | constants.SSL_OP_NO_SSLv3 | constants.SSL_OP_NO_TLSv1,
      rejectUnauthorized: false  // Noncompliant
    };

    var req = https.request(options, (res) => {
      res.on('data', (d) => {});
    }); // Noncompliant
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		// [request] invalid
		{
			Code: `
      const request = require('request');

      var socket = request.get({
          url: 'https://self-signed.badssl.com',
          secureProtocol: 'TLSv1_2_method',
          rejectUnauthorized: false  // Noncompliant
      }); // Noncompliant
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		// [tls] invalid
		{
			Code: `
      const tls = require('tls');

      var options = {
          rejectUnauthorized: false  // Noncompliant
      };
      var socket = tls.connect(443, "self-signed.badssl.com", options, () => {}); // Noncompliant
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		// [tls] invalid
		{
			Code: `
      const tls = require('node:tls');

      var options = {
          rejectUnauthorized: false  // Noncompliant
      };
      var socket = tls.connect(443, "self-signed.badssl.com", options, () => {}); // Noncompliant
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		// Go-only: a parenthesised callee is reported without its parentheses, as the
		// ESTree callee range has none.
		{
			Code: `const https = require('https');
(https.request)({ rejectUnauthorized: false });`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 2, Column: 2, EndLine: 2, EndColumn: 15},
			},
		},
	})
}
