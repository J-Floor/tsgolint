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
// Go translation of SonarJS rules/S4423/unit.test.ts and S4423/cb.test.ts + cb.fixture.js (master @ 7d097df4).
//
// DIVERGENCES:
//   - unit.test.ts uses DefaultParserRuleTester (no type information); the rule does
//     not use types, so its cases run unchanged on a JavaScript file (repro.js,
//     tsconfig.checkJs.json).
//   - Where the TS gives only `errors: N`, N `{MessageId}` entries are listed, with the
//     message id of the issue (all are useMinimumTLS or useSecureTLS).
//   - The comment-based fixture is one invalid case holding the whole fixture, with one
//     error per `// NonCompliant` marker; the compliant lines are covered by the exact
//     error count. The message ids are given per message text and callee: the TS
//     checks only the text.

package weak_ssl

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

type e = rule_tester.InvalidTestCaseError

func js(code string, errors ...rule_tester.InvalidTestCaseError) rule_tester.InvalidTestCase {
	return rule_tester.InvalidTestCase{Code: code, FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Errors: errors}
}

func validJs(code string) rule_tester.ValidTestCase {
	return rule_tester.ValidTestCase{Code: code, FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json"}
}

func useSecure(n int) []rule_tester.InvalidTestCaseError {
	errs := make([]rule_tester.InvalidTestCaseError, n)
	for i := range errs {
		errs[i] = e{MessageId: "useSecureTLS"}
	}
	return errs
}

func min(n int) []rule_tester.InvalidTestCaseError {
	errs := make([]rule_tester.InvalidTestCaseError, n)
	for i := range errs {
		errs[i] = e{MessageId: "useMinimumTLS"}
	}
	return errs
}

func TestWeakSsl(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &WeakSslRule, []rule_tester.ValidTestCase{
		validJs(`
      const tls = require('tls');
      const constants = require('constants');
      tls.connect({
        minVersion: 'TLSv1.2',
        maxVersion: 'TLSv1.2'
      });
      
      tls.connect(port, {
        minVersion: 'TLSv1.2',
        maxVersion: 'TLSv1.3'
      });
      
      tls.connect(port, url, {
        minVersion: 'TLSv1.3',
        maxVersion: 'TLSv1.3'
      });
    `),
		validJs(`
      const request = require('request');
      const constants = require('constants');
      
      var socket5 = request.get({
          url: 'https://www.google.com/',
                    
          secureProtocol: 'TLSv1_2_method' // Compliant
      });
      `),
		validJs(`
    const https = require('https');
    
    var options17 = {
      hostname: 'www.google.com',
      port: 443,
      path: '/',
      method: 'GET',
      secureProtocol: 'TLSv1_2_method'
    };

    https.request(options17, (res) => {
      console.log('statusCode:', res.statusCode);
      console.log('headers:', res.headers);
    
      res.on('data', (d) => {
        process.stdout.write(d);
      });
    }); `),
		validJs(`
        var options3 = {
          hostname: 'www.google.com',
          port: 443,
          path: '/',
          method: 'GET',
          secureOptions: constants.SSL_OP_NO_SSLv2 | constants.SSL_OP_NO_SSLv3 | constants.SSL_OP_NO_TLSv1 | constants.SSL_OP_NO_TLSv1_1
        };
        
        var req3 = https.request(options3, (res) => {
          console.log('statusCode:', res.statusCode);
          console.log('headers:', res.headers);
        
          res.on('data', (d) => {
            process.stdout.write(d);
          });
        }); // Compliant
      `),
		validJs(`
      const https = require('https');
      const constants = require('constants');
      
      var options = {
        hostname: 'www.google.com',
        port: 443,
        path: '/',
        method: 'GET',
        secureOptions: opts() | constants.SSL_OP_NO_SSLv3 | constants.SSL_OP_NO_TLSv1
      };
      
      var req = https.request(options, (res) => {
        console.log('statusCode:', res.statusCode);
        console.log('headers:', res.headers);
      
        res.on('data', (d) => {
          process.stdout.write(d);
        });
      });
      `),
	}, []rule_tester.InvalidTestCase{
		js(`
      const tls = require('node:tls');
      const constants = require('constants');
      tls.connect({
        minVersion: 'TLSv1.1',
      });
      `, min(1)...),
		js(`
      const tls = require('tls');
      const constants = require('constants');
      tls.connect({
        minVersion: 'TLSv1.1',
        maxVersion: 'TLSv1.2'
      });
      `,
			// Change 'minVersion' to use at least TLS v1.2.
			e{MessageId: "useMinimumTLS", Line: 5, Column: 21, EndLine: 5, EndColumn: 30},
		),
		js(`
      const tls = require('tls');
      const constants = require('constants');
      tls.connect({
        minVersion: 'TLSv1.1',
        maxVersion: 'TLSv1.1'
      });
      
      tls.connect(port, {
        minVersion: 'TLSv1.1',
      });
      
      tls.connect(port, url, {
        maxVersion: 'TLSv1.1'
      });
    `, min(4)...),
		js(`
      const https = require('https');
      const constants = require('constants');
      
      var options23 = {
        minVersion: 'TLSv1.1',  // Noncompliant
        maxVersion: 'TLSv1.1' // Noncompliant
      }
      
      var req23 = https.request(options23);
      `,
			// Change 'minVersion' to use at least TLS v1.2.
			e{MessageId: "useMinimumTLS", Line: 6, Column: 21, EndLine: 6, EndColumn: 30},
			// Change 'maxVersion' to use at least TLS v1.2.
			e{MessageId: "useMinimumTLS", Line: 7, Column: 21, EndLine: 7, EndColumn: 30},
		),
		js(`
      const https = require('node:https');
      const constants = require('node:constants');

      var options23 = {
        minVersion: 'TLSv1.1',  // Noncompliant
        maxVersion: 'TLSv1.1' // Noncompliant
      }

      var req23 = https.request(options23);
      `, min(2)...),
		js(`
        const request = require('request');
        const constants = require('constants');

        var socket25 = request.get({
            url: 'https://www.google.com/',
            minVersion: 'TLSv1.1',  // Noncompliant
            maxVersion: 'TLSv1.1' // Noncompliant
        }); // Noncompliant
      `, min(2)...),
		js(`
      const https = require('https');
      const constants = require('constants');
      var options5 = {
        secureProtocol: 'SSLv3_method'
      }

      var req5 = https.request(options5);      
      `,
			// Change 'secureProtocol' to use at least TLS v1.2.
			e{MessageId: "useMinimumTLS", Line: 5, Column: 25, EndLine: 5, EndColumn: 39},
		),
		js(`
      const request = require('request');
      const constants = require('constants');
      
      var socket18 = request.get({
          url: 'https://www.google.com/',
          secureProtocol: 'DTLSv1_client_method' // Noncompliant
      });
      `, min(1)...),
		js(`
      const https = require('https');
      const constants = require('constants');
      
      var options = {
        hostname: 'www.google.com',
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
      });
            `,
			// Change 'secureOptions' to allow only secure TLS versions.
			e{MessageId: "useSecureTLS", Line: 10, Column: 9, EndLine: 10, EndColumn: 105},
		),
		js(`        
        const tls = require('tls');
        const constants = require('constants');
        var options1 = {
          secureOptions: constants.SSL_OP_NO_SSLv2 | constants.SSL_OP_NO_SSLv3 | constants.SSL_OP_NO_TLSv1 
        };
        
        tls.createSecureContext(options1);    
      `, useSecure(1)...),
		js(`        
        const tls = require('tls');
        const c = require('constants');
        var options1 = {
          secureOptions: c.SSL_OP_NO_SSLv2 | c.SSL_OP_NO_SSLv3 | c.SSL_OP_NO_TLSv1 
        };
        
        tls.createSecureContext(options1);    
      `, useSecure(1)...),
		// cb.fixture.js
		js(`import agw from 'aws-cdk-lib/aws-apigateway';
import es from 'aws-cdk-lib/aws-elasticsearch';
import oss from 'aws-cdk-lib/aws-opensearchservice';

function f(unknownValue) {
  //wrong prop values
  new agw.CfnDomainName(this, 'Example', {
    securityPolicy: 'TLS_1_0' // NonCompliant {{Change this code to enforce TLS 1.2 or above.}}
    //              ^^^^^^^^^
  });

  new agw.DomainName(this, 'Example', {
    securityPolicy: agw.SecurityPolicy.TLS_1_0, // NonCompliant {{Change this code to enforce TLS 1.2 or above.}}
    //              ^^^^^^^^^^^^^^^^^^^^^^^^^^
  });

  new es.CfnDomain(this, 'Example', {
    domainEndpointOptions: {
      tlsSecurityPolicy: 'Policy-Min-TLS-1-0-2019-07', // NonCompliant {{Change this code to enforce TLS 1.2 or above.}}
      //                 ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    },
  });

  new es.Domain(this, 'ExplicitlyNonCompliant', {
    tlsSecurityPolicy: es.TLSSecurityPolicy.TLS_1_0, // NonCompliant {{Change this code to enforce TLS 1.2 or above.}}
    //                 ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  });

  new oss.CfnDomain(this, 'Example', {
    domainEndpointOptions: {
      tlsSecurityPolicy: 'Policy-Min-TLS-1-0-2019-07', // NonCompliant {{Change this code to enforce TLS 1.2 or above.}}
      //                 ^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    },
  });

  new oss.Domain(this, 'Example', {
    tlsSecurityPolicy: oss.TLSSecurityPolicy.TLS_1_0, // NonCompliant {{Change this code to enforce TLS 1.2 or above.}}
    //                 ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  });

  const opts = {};
  //ignore spreads on arguments
  new agw.CfnDomainName(...opts);
  //doesn't match fqn
  new CfnDomainName(this, 'Example');

//missing props
  new agw.CfnDomainName(this, 'Example');  // NonCompliant {{Change this code to enforce TLS 1.2 or above.}}
  new agw.DomainName(this, 'Example');
  new es.CfnDomain(this, 'Example'); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
  new es.Domain(this, 'ExplicitlyNonCompliant'); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
  new oss.CfnDomain(this, 'Example'); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
  new oss.Domain(this, 'Example'); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}

  new agw.CfnDomainName(this, 'Example', undefined);  // NonCompliant {{Change this code to enforce TLS 1.2 or above.}}
  new agw.DomainName(this, 'Example', undefined);
  new es.CfnDomain(this, 'Example', undefined); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
  new es.Domain(this, 'ExplicitlyNonCompliant', undefined); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
  new oss.CfnDomain(this, 'Example', undefined); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
  new oss.Domain(this, 'Example', undefined); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}

  new agw.CfnDomainName(this, 'Example', {securityPolicy: undefined}); // NonCompliant {{Change this code to enforce TLS 1.2 or above.}}
  new agw.DomainName(this, 'Example', {securityPolicy: undefined});
  new es.CfnDomain(this, 'Example', {domainEndpointOptions: {tlsSecurityPolicy: undefined}}); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
  new es.CfnDomain(this, 'Example', {domainEndpointOptions: {}}); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
  new es.CfnDomain(this, 'Example', {domainEndpointOptions: undefined}); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
  new es.Domain(this, 'ExplicitlyNonCompliant', {tlsSecurityPolicy: undefined}); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
  new oss.CfnDomain(this, 'Example', {domainEndpointOptions: {tlsSecurityPolicy: undefined}}); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
  new oss.CfnDomain(this, 'Example', {domainEndpointOptions: {}}); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
  new oss.CfnDomain(this, 'Example', {domainEndpointOptions: undefined}); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
  new oss.Domain(this, 'Example', {tlsSecurityPolicy: undefined}); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}

  new agw.CfnDomainName(this, 'Example', opts); // NonCompliant {{Change this code to enforce TLS 1.2 or above.}}
  new agw.DomainName(this, 'Example', opts);
  new es.CfnDomain(this, 'Example', opts); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
  new es.Domain(this, 'ExplicitlyNonCompliant', opts); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
  new oss.CfnDomain(this, 'Example', opts); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
  new oss.Domain(this, 'Example', opts); // NonCompliant {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}

//unknown props
  new agw.CfnDomainName(this, 'Example', unknownValue);
  new agw.DomainName(this, 'Example', unknownValue);
  new es.CfnDomain(this, 'Example', unknownValue);
  new es.Domain(this, 'ExplicitlyNonCompliant', unknownValue);
  new oss.CfnDomain(this, 'Example', unknownValue);
  new oss.Domain(this, 'Example', unknownValue);

  new agw.CfnDomainName(this, 'Example', {...unknownValue});
  new agw.DomainName(this, 'Example', {...unknownValue});
  new es.CfnDomain(this, 'Example', {...unknownValue});
  new es.Domain(this, 'ExplicitlyNonCompliant', {...unknownValue});
  new oss.CfnDomain(this, 'Example', {...unknownValue});
  new oss.Domain(this, 'Example', {...unknownValue});

  new agw.CfnDomainName(this, 'Example', {securityPolicy: unknownValue});
  new agw.DomainName(this, 'Example', {securityPolicy: unknownValue});
  new es.CfnDomain(this, 'Example', {domainEndpointOptions: {tlsSecurityPolicy: unknownValue}});
  new es.CfnDomain(this, 'Example', {domainEndpointOptions: unknownValue});
  new es.Domain(this, 'ExplicitlyNonCompliant', {tlsSecurityPolicy: unknownValue});
  new oss.CfnDomain(this, 'Example', {domainEndpointOptions: {tlsSecurityPolicy: unknownValue}});
  new oss.CfnDomain(this, 'Example', {domainEndpointOptions: unknownValue});
  new oss.Domain(this, 'Example', {tlsSecurityPolicy: unknownValue});


  new agw.CfnDomainName(this, 'Example', {securityPolicy: 'TLS_1_2'});
  new agw.DomainName(this, 'Example', {securityPolicy: agw.SecurityPolicy.TLS_1_2});
  new es.CfnDomain(this, 'Example', {domainEndpointOptions: {tlsSecurityPolicy: 'Policy-Min-TLS-1-2-2019-07'}});
  new es.Domain(this, 'ExplicitlyNonCompliant', {tlsSecurityPolicy: es.TLSSecurityPolicy.TLS_1_2});
  new oss.CfnDomain(this, 'Example', {domainEndpointOptions: {tlsSecurityPolicy: 'Policy-Min-TLS-1-2-2019-07'}});
  new oss.Domain(this, 'Example', {tlsSecurityPolicy: oss.TLSSecurityPolicy.TLS_1_2});

  // tls >= 1.2 with perfect forward secrecy
  new es.CfnDomain(this, 'Example', {domainEndpointOptions: {tlsSecurityPolicy: 'Policy-Min-TLS-1-2-PFS-2023-10'}});
  new es.Domain(this, 'ExplicitlyNonCompliant', {tlsSecurityPolicy: es.TLSSecurityPolicy.TLS_1_2_PFS});
  new oss.CfnDomain(this, 'Example', {domainEndpointOptions: {tlsSecurityPolicy: 'Policy-Min-TLS-1-2-PFS-2023-10'}});
  new oss.Domain(this, 'Example', {tlsSecurityPolicy: oss.TLSSecurityPolicy.TLS_1_2_PFS});


}
`,
			// {{Change this code to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSApiGateway", Line: 8, Column: 21, EndLine: 8, EndColumn: 30},
			// {{Change this code to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSApiGateway", Line: 13, Column: 21, EndLine: 13, EndColumn: 47},
			// {{Change this code to enforce TLS 1.2 or above.}}
			e{MessageId: "enforceTLS12", Line: 19, Column: 26, EndLine: 19, EndColumn: 54},
			// {{Change this code to enforce TLS 1.2 or above.}}
			e{MessageId: "enforceTLS12", Line: 25, Column: 24, EndLine: 25, EndColumn: 52},
			// {{Change this code to enforce TLS 1.2 or above.}}
			e{MessageId: "enforceTLS12", Line: 31, Column: 26, EndLine: 31, EndColumn: 54},
			// {{Change this code to enforce TLS 1.2 or above.}}
			e{MessageId: "enforceTLS12", Line: 37, Column: 24, EndLine: 37, EndColumn: 53},
			// {{Change this code to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSApiGateway", Line: 48},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 50},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 51},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 52},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 53},
			// {{Change this code to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSApiGateway", Line: 55},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 57},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 58},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 59},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 60},
			// {{Change this code to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSApiGateway", Line: 62},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 64},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 65},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 66},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 67},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 68},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 69},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 70},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 71},
			// {{Change this code to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSApiGateway", Line: 73},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 75},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 76},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 77},
			// {{Omitting "tlsSecurityPolicy" enables a deprecated version of TLS. Set it to enforce TLS 1.2 or above.}}
			e{MessageId: "AWSOpenElasticSearch", Line: 78},
		),
	})
}
