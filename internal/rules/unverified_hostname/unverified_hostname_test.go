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
// Go translation of SonarJS rules/S5527/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The SonarJS cases run without type information (DefaultParserRuleTester,
//     JavaScript); the Go cases run as TypeScript with type information.
//   - Secondary locations are not asserted by the Go rule tester (they are
//     written to the snapshot); they are kept as comments (line:column-endLine:endColumn,
//     1-based lines, 0-based columns, as in the SonarJS encoding).
//   - Cases with `errors: 1` have one {MessageId: "message"} entry.
//   - Go-only invalid case: a parenthesised callee is reported on the unparenthesised
//     callee, as the ESTree callee range has no parentheses.
//   - The cases' explanatory comments are not carried over.

package unverified_hostname

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestUnverifiedHostnameRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &UnverifiedHostnameRule, []rule_tester.ValidTestCase{
		// [https] valid
		{
			Code: `
      const https = require('https');
      const constants = require('constants');
      var options = {
        hostname: 'wrong.host.badssl.com',
        port: 443,
        path: '/',
        method: 'GET',
        secureOptions: constants.SSL_OP_NO_SSLv2 | constants.SSL_OP_NO_SSLv3 | constants.SSL_OP_NO_TLSv1,
        rejectUnauthorized: true,
        checkServerIdentity: (servername, peer) => {
          console.log("test2: checkServerIdentity");
          if (servername !== "www.google.com") {
            return new Error ('Error');
          }
        }
      };
      
      var req = https.request(options, (res) => {
        res.on('data', (d) => {});
      }); // Compliant: rejectUnauthorized to true and some checks inside checkServerIdentity
            `,
		},
		// [https] valid
		{
			Code: `
      const https = require('https');
      const constants = require('constants');
      var options = {
        hostname: 'wrong.host.badssl.com',
        port: 443,
        path: '/',
        method: 'GET',
        secureOptions: constants.SSL_OP_NO_SSLv2 | constants.SSL_OP_NO_SSLv3 | constants.SSL_OP_NO_TLSv1,
        checkServerIdentity: (servername, peer) => {
          if (servername !== "www.google.com") {
            return new Error ('Error');
          }
        }
      };
      
      var req = https.request(options, (res) => {
        res.on('data', (d) => {});
      }); // Compliant: rejectUnauthorized is true by default and some checks inside checkServerIdentity
            `,
		},
		// [https] valid
		{
			Code: `
      const https = require('https');
      const constants = require('constants');
      var options = {
        hostname: 'wrong.host.badssl.com',
        port: 443,
        path: '/',
        method: 'GET',
        secureOptions: constants.SSL_OP_NO_SSLv2 | constants.SSL_OP_NO_SSLv3 | constants.SSL_OP_NO_TLSv1,
      };
      
      var req = https.request(options, (res) => {      
        res.on('data', (d) => {});
      }); // Compliant: rejectUnauthorized is true by default and default checkServerIdentity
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
      var options = {hostname: 'wrong.host.badssl.com',}
      if (x) {
        options = {port: 443,};
      }
      var req = https.request(options, (res) => {});
            `,
		},
		// [https] valid
		{
			Code: `
      const https = require('https');
      rejectUnauthorized = false;
      if (x) {
        rejectUnauthorized = true;
      }
      var options = {rejectUnauthorized};
      var req = https.request(options, (res) => {});
            `,
		},
		// [https] valid
		{
			Code: `
      const https = require('https');
      https.unknown();
            `,
		},
		// [https] valid
		{
			Code: `
      const https = require('https');
      const constants = require('constants');

      var options = {
        hostname: 'wrong.host.badssl.com',
        port: 443,
        path: '/',
        method: 'GET',
        secureOptions: constants.SSL_OP_NO_SSLv2 | constants.SSL_OP_NO_SSLv3 | constants.SSL_OP_NO_TLSv1,
        checkServerIdentity: (a, b) => checkIdentity(a, b)
      };
      
      var req = https.request(options, (res) => {
        res.on('data', (d) => {});
      });
            `,
		},
		// [https] valid
		{
			Code: `
      const https = require('https');
      const constants = require('constants');

      var options = {
        hostname: 'wrong.host.badssl.com',
        port: 443,
        path: '/',
        method: 'GET',
        secureOptions: constants.SSL_OP_NO_SSLv2 | constants.SSL_OP_NO_SSLv3 | constants.SSL_OP_NO_TLSv1,
        checkServerIdentity: function() {
          return (function() {
            return new Error();
          })();
        }
      };
      
      var req = https.request(options, (res) => {
        res.on('data', (d) => {});
      });
            `,
		},
		// [request] valid
		{
			Code: `
      const request = require('request');

      var socket = request.get({
        url: 'https://wrong.host.badssl.com',
        secureProtocol: 'TLSv1_2_method',
        rejectUnauthorized: true,
        checkServerIdentity: (servername, peer) => {
          console.log("checkServerIdentity");
          if (servername !== "www.google.com") {
            return new Error ('Error');
          }
        }
      });
            `,
		},
		// [request] valid
		{
			Code: `
      const request = require('request');

      var socket = request.get({
        url: 'https://wrong.host.badssl.com',
        secureProtocol: 'TLSv1_2_method',
        checkServerIdentity: (servername, peer) => {
          console.log("checkServerIdentity");
          if (servername !== "www.google.com") {
            return new Error ('Error');
          }
        }
      });
            `,
		},
		// [request] valid
		{
			Code: `
      const request = require('request');
      
      var socket = request.get({
        url: 'https://wrong.host.badssl.com',
        secureProtocol: 'TLSv1_2_method'
      });
            `,
		},
		// [request] valid
		{
			Code: `
      const request = require('request');
      request.unknown();
            `,
		},
		// [tls] valid
		{
			Code: `
      const tls = require('tls');

      var options = {
          checkServerIdentity: (servername, peer) => {
              console.log("checkServerIdentity");
              if (servername !== "www.google.com") {
                  return new Error ('Error');  // Compliant: there is at least one check on the servername argument and rejectUnauthorized: true
              }
          },
          rejectUnauthorized: true
      };

      var socket = tls.connect(443, "www.google.fr", options, () => {
        process.stdin.pipe(socket);
        process.stdin.resume();
      });
            `,
		},
		// [tls] valid
		{
			Code: `
      const tls = require('tls');

      var options = {
        checkServerIdentity: (servername, peer) => {
            console.log("checkServerIdentity");
            if (servername !== "www.google.com") {
                return new Error ('Error');  // Compliant: there is at least one check on the servername argument that throw Error and rejectUnauthorized: true
            }
        }
      };

      var socket = tls.connect(443, "www.google.fr", options, () => {
        process.stdin.pipe(socket);
        process.stdin.resume();
      });
            `,
		},
		// [tls] valid
		{
			Code: `
      const tls = require('tls');
      tls.unknown();
            `,
		},
	}, []rule_tester.InvalidTestCase{
		// [https] invalid
		{
			Code: `
      const https = require('https');
      const constants = require('constants');
      
      var options = {
        hostname: 'wrong.host.badssl.com',
        port: 443,
        path: '/',
        method: 'GET',
        secureOptions: constants.SSL_OP_NO_SSLv2 | constants.SSL_OP_NO_SSLv3 | constants.SSL_OP_NO_TLSv1,
        rejectUnauthorized: false,
        checkServerIdentity: (servername, peer) => {
          console.log("test1: checkServerIdentity");
          if (servername !== "www.google.com") {
            return new Error ('Error');
          }
        }
      };
      
      var req = https.request(options, (res) => {
        res.on('data', (d) => {});
      }); // Noncompliant: rejectUnauthorized is false
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				// secondary: 5:20-18:7
				// secondary: 11:8-11:33 "Set \"rejectUnauthorized\" to \"true\"."
				{MessageId: "message", Line: 20, Column: 17, EndLine: 20, EndColumn: 30},
			},
		},
		// [https] invalid
		{
			Code: `
      const https = require('node:https');
      const constants = require('node:constants');

      var options = {
        hostname: 'wrong.host.badssl.com',
        port: 443,
        path: '/',
        method: 'GET',
        secureOptions: constants.SSL_OP_NO_SSLv2 | constants.SSL_OP_NO_SSLv3 | constants.SSL_OP_NO_TLSv1,
        rejectUnauthorized: false,
        checkServerIdentity: (servername, peer) => {
          console.log("test1: checkServerIdentity");
          if (servername !== "www.google.com") {
            return new Error ('Error');
          }
        }
      };

      var req = https.request(options, (res) => {
        res.on('data', (d) => {});
      }); // Noncompliant: rejectUnauthorized is false
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		// [https] invalid
		{
			Code: `
      const https = require('https');
      const constants = require('constants');

      var options = {
        hostname: 'wrong.host.badssl.com',
        port: 443,
        path: '/',
        method: 'GET',
        secureOptions: constants.SSL_OP_NO_SSLv2 | constants.SSL_OP_NO_SSLv3 | constants.SSL_OP_NO_TLSv1,
        checkServerIdentity: function() {} // Noncompliant: there is no test cases
      };
      
      var req = https.request(options, (res) => {
        res.on('data', (d) => {});
      }); // Noncompliant
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				// secondary: 5:20-12:7
				// secondary: 11:8-11:42
				{MessageId: "message", Line: 14, Column: 17, EndLine: 14, EndColumn: 30},
			},
		},
		// [https] invalid
		{
			Code: `
      const https = require('https');
      const constants = require('constants');

      var options = {
        hostname: 'wrong.host.badssl.com',
        port: 443,
        path: '/',
        method: 'GET',
        secureOptions: constants.SSL_OP_NO_SSLv2 | constants.SSL_OP_NO_SSLv3 | constants.SSL_OP_NO_TLSv1,
        checkServerIdentity: function() {
          function doSomething() {
            return new Error();
          }
        } // Noncompliant: there is no test cases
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
        url: 'https://wrong.host.badssl.com',
        secureProtocol: 'TLSv1_2_method',
        rejectUnauthorized: false,  // Noncompliant
        checkServerIdentity: (servername, peer) => {
          console.log("checkServerIdentity");
          if (servername !== "www.google.com") {
            return new Error ('Error');
          }
        }
      });  // Noncompliant: rejectUnauthorized to true
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				// secondary: 7:8-7:33 "Set \"rejectUnauthorized\" to \"true\"."
				{MessageId: "message", Line: 4, Column: 20, EndLine: 4, EndColumn: 31},
			},
		},
		// [request] invalid
		{
			Code: `
      const request = require('request');

      var socket = request.get({
        url: 'https://wrong.host.badssl.com',
        secureProtocol: 'TLSv1_2_method',
        checkServerIdentity: function() {}  // Noncompliant: there is no test cases
      });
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
        url: 'https://wrong.host.badssl.com',
        secureProtocol: 'TLSv1_2_method',
        checkServerIdentity: function() {
          return true;
        }  // Noncompliant: there is no test cases
      });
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
        checkServerIdentity: (servername, peer) => {
            console.log("checkServerIdentity");
            if (servername !== "www.google.com") {
                return new Error ('Error');
            }
        },
        rejectUnauthorized: false // Noncompliant
      };

      var socket = tls.connect(443, "www.google.fr", options, () => {
        process.stdin.pipe(socket);
        process.stdin.resume();
      });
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
        checkServerIdentity: (servername, peer) => {
            console.log("checkServerIdentity");
            if (servername !== "www.google.com") {
                return new Error ('Error');
            }
        },
        rejectUnauthorized: false // Noncompliant
      };

      var socket = tls.connect(443, "www.google.fr", options, () => {
        process.stdin.pipe(socket);
        process.stdin.resume();
      });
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
        checkServerIdentity: function() {}  // Noncompliant: there is no test cases
      };
    
      var socket = tls.connect(443, "www.google.fr", options, () => {
        process.stdin.pipe(socket);
        process.stdin.resume();
      });
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		// Go-only: a parenthesised callee is reported without its parentheses, as the
		// ESTree callee range has none.
		{
			Code: `const https = require('https');
(https.request)({ checkServerIdentity: () => {} });`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 2, Column: 2, EndLine: 2, EndColumn: 15},
			},
		},
	})
}
