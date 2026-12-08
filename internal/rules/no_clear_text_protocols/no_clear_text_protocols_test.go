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
// Go translation of SonarJS rules/S5332/unit.test.ts and rules/S5332/cb.test.ts with its
// cb.fixture.js (master @ 7d097df4).
//
// DIVERGENCES:
//   - unit.test.ts uses DefaultParserRuleTester (no type information). Every case runs on a
//     JavaScript file (repro.js, tsconfig.checkJs.json) with the same expectations; none
//     of them depends on types.
//   - The corpus cases (`corpus.safeUrls` valid, `corpus.unsafeUrls` invalid with
//     `<json> + path`) are built at run time from testdata/cleartext-protocol-corpus.json,
//     the file of @sonarsource/analyzer-commons-configurations 2.38.0-15747. The code of a
//     corpus case is JSON.stringify(value): a JSON encoder without HTML escaping. Go also
//     escapes U+2028/U+2029 (`\u2028`) where JS JSON.stringify writes them raw; the cooked
//     string value is identical.
//   - The cases with `errors: N` become N `{MessageId: "insecureProtocol"}` entries; the
//     three cases and the ftp case that give a message check the text through the snapshot
//     (Go cases check message ids): ws -> "Using ws protocol is insecure. Use wss instead.",
//     smtp -> "... smtps instead.", mqtt -> "... mqtts instead.", ftp -> "Using ftp protocol
//     is insecure. Use sftp, scp or ftps instead." with its range (4:7-4:16).
//   - The comments the TS puts between the case objects are not repeated.
//   - Go test code is the TS template literal after JS escape processing (`\${port}` is
//     `${port}`).
//   - cb.fixture.js (testdata/cb.fixture.js, verbatim) is one invalid case with one entry
//     per `Noncompliant` comment: Line, and Column/EndLine/EndColumn where a `^^^` line
//     gives the range. The messages of the fixture are checked through the message ids
//     (replicationGroup, streamEncryptionDisabled, noSSLTLS) and the snapshot. cb.test.ts
//     has no options file.

package no_clear_text_protocols

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

//go:embed testdata/cb.fixture.js
var cbFixture string

// jsonStringify is JSON.stringify(value) for a string.
func jsonStringify(t *testing.T, value string) string {
	t.Helper()
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		t.Fatal(err)
	}
	return string(bytes.TrimSuffix(buf.Bytes(), []byte("\n")))
}

func dedupe(values []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, value := range values {
		if !seen[value] {
			seen[value] = true
			out = append(out, value)
		}
	}
	return out
}

func TestNoClearTextProtocols(t *testing.T) {
	t.Parallel()
	corpus := loadCorpus(t)

	valid := []rule_tester.ValidTestCase{}
	for _, value := range dedupe(corpus.SafeUrls) {
		valid = append(valid, rule_tester.ValidTestCase{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: jsonStringify(t, value)})
	}
	valid = append(valid, validUnitCases...)

	invalid := []rule_tester.InvalidTestCase{}
	// A standalone bare scheme is allowed by the rule; concatenation must still report it.
	for _, value := range dedupe(corpus.UnsafeUrls) {
		invalid = append(invalid, rule_tester.InvalidTestCase{
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Code:     jsonStringify(t, value) + " + path",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "insecureProtocol"}},
		})
	}
	invalid = append(invalid, invalidUnitCases...)

	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoClearTextProtocolsRule, valid, invalid)
}

func TestNoClearTextProtocolsCommentBased(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoClearTextProtocolsRule, []rule_tester.ValidTestCase{}, []rule_tester.InvalidTestCase{
		{
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Code:     cbFixture,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "replicationGroup", Line: 51, Column: 7, EndLine: 51, EndColumn: 26},
				{MessageId: "replicationGroup", Line: 53, Column: 7, EndLine: 53, EndColumn: 26},
				{MessageId: "replicationGroup", Line: 55, Column: 53, EndLine: 55, EndColumn: 55},
				{MessageId: "replicationGroup", Line: 58, Column: 31, EndLine: 58, EndColumn: 36},
				{MessageId: "replicationGroup", Line: 62, Column: 33, EndLine: 62, EndColumn: 38},
				{MessageId: "replicationGroup", Line: 67},
				{MessageId: "replicationGroup", Line: 72, Column: 31, EndLine: 72, EndColumn: 40},
				{MessageId: "replicationGroup", Line: 78, Column: 5, EndLine: 78, EndColumn: 29},
				{MessageId: "replicationGroup", Line: 84},
				{MessageId: "streamEncryptionDisabled", Line: 96, Column: 19, EndLine: 96, EndColumn: 47},
				{MessageId: "streamEncryptionDisabled", Line: 102, Column: 7, EndLine: 102, EndColumn: 17},
				{MessageId: "streamEncryptionDisabled", Line: 107, Column: 7, EndLine: 107, EndColumn: 17},
				{MessageId: "streamEncryptionDisabled", Line: 111, Column: 9, EndLine: 111, EndColumn: 18},
				{MessageId: "streamEncryptionDisabled", Line: 113, Column: 9, EndLine: 113, EndColumn: 18},
				{MessageId: "streamEncryptionDisabled", Line: 116, Column: 56, EndLine: 116, EndColumn: 58},
				{MessageId: "streamEncryptionDisabled", Line: 120, Column: 25, EndLine: 120, EndColumn: 34},
				{MessageId: "noSSLTLS", Line: 210, Column: 27, EndLine: 210, EndColumn: 52},
				{MessageId: "noSSLTLS", Line: 214},
				{MessageId: "noSSLTLS", Line: 219},
				{MessageId: "noSSLTLS", Line: 223},
				{MessageId: "noSSLTLS", Line: 233},
				{MessageId: "noSSLTLS", Line: 245},
				{MessageId: "noSSLTLS", Line: 251},
				{MessageId: "noSSLTLS", Line: 268, Column: 17, EndLine: 268, EndColumn: 23},
				{MessageId: "noSSLTLS", Line: 274, Column: 17, EndLine: 274, EndColumn: 22},
				{MessageId: "noSSLTLS", Line: 297, Column: 11, EndLine: 297, EndColumn: 15},
				{MessageId: "noSSLTLS", Line: 303, Column: 15, EndLine: 303, EndColumn: 39},
				{MessageId: "noSSLTLS", Line: 321, Column: 45, EndLine: 321, EndColumn: 59},
				{MessageId: "noSSLTLS", Line: 324, Column: 45, EndLine: 324, EndColumn: 60},
				{MessageId: "noSSLTLS", Line: 335, Column: 11, EndLine: 335, EndColumn: 15},
				{MessageId: "noSSLTLS", Line: 340, Column: 71, EndLine: 340, EndColumn: 85},
				{MessageId: "noSSLTLS", Line: 343, Column: 71, EndLine: 343, EndColumn: 86},
				{MessageId: "noSSLTLS", Line: 348, Column: 15, EndLine: 348, EndColumn: 39},
				{MessageId: "noSSLTLS", Line: 359},
				{MessageId: "noSSLTLS", Line: 370},
				{MessageId: "noSSLTLS", Line: 373},
				{MessageId: "noSSLTLS", Line: 375},
				{MessageId: "noSSLTLS", Line: 377},
				{MessageId: "noSSLTLS", Line: 380},
				{MessageId: "noSSLTLS", Line: 385, Column: 19, EndLine: 385, EndColumn: 21},
				{MessageId: "noSSLTLS", Line: 393, Column: 19, EndLine: 393, EndColumn: 29},
				{MessageId: "noSSLTLS", Line: 403},
				{MessageId: "noSSLTLS", Line: 410},
				{MessageId: "noSSLTLS", Line: 413},
				{MessageId: "noSSLTLS", Line: 416},
				{MessageId: "noSSLTLS", Line: 418},
				{MessageId: "noSSLTLS", Line: 420},
				{MessageId: "noSSLTLS", Line: 435},
				{MessageId: "noSSLTLS", Line: 442},
				{MessageId: "noSSLTLS", Line: 449},
				{MessageId: "noSSLTLS", Line: 453},
				{MessageId: "noSSLTLS", Line: 456},
				{MessageId: "noSSLTLS", Line: 459},
				{MessageId: "noSSLTLS", Line: 460},
			},
		},
	})
}

var validUnitCases = []rule_tester.ValidTestCase{
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `fetch("HTTP://WWW.TOPOGRAFIX.COM/gpx/1/1");`},
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
      ga.src = ('https:' == document.location.protocol ? 'https://ssl' : 'http://www')
        + '.google-analytics.com/ga.js';
      `},
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
      // Non sensitive url scheme
      url = "https://";
      url = "sftp://";
      url = "ftps://";
      url = "scp://";
      url = "ssh://";
      url = "wss://";
      url = "ircs://";
      url = "smtps://";
      url = "ldaps://";

      // We only report strings starting with the sensitive url scheme.
      doc = "See http://exemple.com";
      doc = "See ftp://exemple.com";
      doc = "See telnet://exemple.com";
      doc = "See ws://exemple.com";
      doc = "See mqtt://exemple.com";

      // New cleartext protocols — safe because of internal/documentation host
      url = "ws://localhost";
      url = "ws://example.com";
      url = "irc://localhost/channel";
      url = "smtp://localhost:25";
      url = "smtp://mail.example.com";
      url = "ldap://localhost/dc=example,dc=com";
      url = "amqp://localhost/vhost";
      url = "amqp://example.com/queue";
      url = "mqtt://localhost:1883";
      url = "mqtt://broker.example.com";
      url = "imap://localhost:143";
      url = "pop3://localhost:110";
      url = "sip://localhost";
      url = "stomp://localhost:61613";
      url = "rtmp://example.com/live";
      url = "gopher://example.com";
      url = "tftp://example.com/file";
      url = "nntp://news.example.com";

      // Loopback — including abbreviated IPv4 forms valid on POSIX systems (APPSEC-3388)
      url = "http://localhost";
      url = "http://127.0.0.1";
      url = "http://127.255.255.254/path";
      url = "http://127.1";
      url = "http://127.0.1";
      url = "http://[::1]/path";
      url = "ftp://user@localhost";

      // Cloud IMDS — link-local range (169.254.0.0/16) and named endpoints
      url = "http://169.254.169.254/latest/meta-data/";
      url = "http://[fd00:ec2::254]/latest/meta-data/";
      url = "http://168.63.129.16/";
      url = "http://100.100.100.200/latest/meta-data/";
      url = "http://metadata.google.internal/computeMetadata/v1";
      url = "http://metadata.internal/";

      // Docker internal hostnames
      url = "http://host.docker.internal:8085/metrics";
      url = "http://gateway.docker.internal";

      // Kubernetes cluster-internal DNS
      url = "http://vault.vault.svc.cluster.local:8200";
      url = "http://auth-service.prod.svc.cluster.local:3001/auth";

      // Template placeholders — lenient fallback prevents false positives
      url = "http://localhost:${port}/api";
      url = "http://user:${password}@localhost";
      `},
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
      const nodemailer = require("nodemailer");

      let transporter = nodemailer.createTransport({
        secure: true,
      });
      `},
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
      const nodemailer = require("nodemailer");

      let transporter = nodemailer.createTransport();
      `},
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
      const nodemailer = require("nodemailer");

      let transporter = nodemailer.createTransport({
        requireTLS: true,
      });
      `},
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
      const nodemailer = require("nodemailer");

      let transporter = nodemailer.createTransport({
        port: 465, // Compliant (port 465 enables encryption automatically)
      });
      `},
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
      var Client = require('ftp');
      var c = new Client();
      c.connect({
        'secure': true
      });
      `},
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
      var Client = require('ftp');
      var c = new Client();
      c.connect();
      `},
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
      require('some-module');
      require();
      import * as estree from 'estree';
      `},
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
      const nodemailer = require("nodemailer");

      let transporter = nodemailer.createTransport({ // OK
        secure: false,
        requireTLS: someGlobalVar,
        port: 1234
      });
      `},
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
      // Bare protocol strings are not flagged — only flagged when used in concatenation
      url = "http://";
      url = "ftp://";
      url = "ws://";
      url = "mqtt://";

      // Protocol used as a check or transformation is not flagged
      url = 'http://'.replace('', foo);
      url = 'http://'.replace('', foo) + bar;
      url.startsWith("http://");

      // Protocol appearing mid-string is not flagged — rule only triggers when the string starts with the protocol
      doc = "Make sure to use https instead of http://";
      doc = "some text that mentions http://";
      `},
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
      // IANA-reserved documentation / placeholder domains
      url = "http://example.example";
      url = "http://subdomain.example.example";
      url = "http://example.com";
      url = "http://someSubdomain.example.com";
      url = "http://example.net";
      url = "http://example.org";
      url = "http://someSubdomain.example.org";
      url = "http://example.test";
      url = "http://subdomain.example.test";
      url = "http://myservice.example";
      url = "http://myapi.test";
      url = "http://db.myapi.test:5432";
      url = "http://myapp.localhost";
      `},
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
      url = "http://xmlns.com";
      `},
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
      import * as ses from '@aws-sdk/client-ses';
      import nodemailer from 'nodemailer';

      const sesClient = new ses.SES({ region: AWS_REGION });
      const transporter = nodemailer.createTransport({
        SES: {
          ses: sesClient,
          aws: ses,
        },
      });`},
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
      const bom = { "$schema": "http://cyclonedx.org/schema/bom-1.5.schema.json" };
      `},
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
      const SNOMED_SYSTEM = "http://snomed.info/sct";

      function isSnomed(coding) {
        return coding.system === SNOMED_SYSTEM;
      }
      `},
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
        // Namespace URI authorities — existing entries
        url = 'http://schemas.microsoft.com/ws/2008/06/identity/claims/groups';
        url = 'http://schemas.microsoft.com/identity/claims/displayname';
        url = 'http://schemas.microsoft.com';
        url = 'http://www.w3.org/2001/XMLSchema';
        url = 'http://schemas.xmlsoap.org/soap/envelope/';

        // Namespace URI authorities — added from CleartextProtocolFilter
        url = 'http://schemas.android.com/apk/res/android';
        url = 'http://hl7.org/fhir';
        url = 'http://schema.org/Person';
        url = 'http://www.springframework.org/schema/beans';
        url = 'http://maven.apache.org/POM/4.0.0';
        url = 'http://ogp.me/ns#';

        // Namespace URI authorities — added for JS-2368 (spec-mandated identifiers, never dereferenced)
        url = 'http://adlnet.gov/expapi/verbs/completed';
        url = 'http://jabber.org/protocol/muc';
        url = 'http://etherx.jabber.org/streams';

        // XMPP stream-feature namespaces live under /features/, not /protocol/
        url = 'http://jabber.org/features/iq-auth';
        url = 'http://jabber.org/features/iq-register';
        url = 'http://jabber.org/features/compress';
      `},
	{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
        url = "http://www.w3.org:${port}/2001/XMLSchema";
      `},
}

var invalidUnitCases = []rule_tester.InvalidTestCase{
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      url = "http://snomed.info/other";
      url = "http://cyclonedx.org:${port}/schema/bom-1.5.schema.json";
      url = "HTTP://CYCLONEDX.ORG:${port}/schema/bom-1.5.schema.json";
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
		},
	},
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      fetch("http://www.topografix.com/api");
      fetch("http://www.topografix.com.anotherdomain.org/GPX/1/1");
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
		},
	},
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      url = "http://192.168.0.1";
      url = "http://10.1.1.123";
      url = "http://subdomain.exemple.com";
      url = "ftp://anonymous@exemple.com";
      url = "telnet://anonymous@exemple.com";
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
		},
	},
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      // New cleartext protocols — public hosts must be flagged
      url = "ws://acme.com";
      url = "rtmp://acme.com/live";
      url = "tftp://acme.com/file";
      url = "gopher://acme.com";
      url = "irc://acme.com/channel";
      url = "smtp://mail.acme.com";
      url = "ldap://acme.com/dc=acme,dc=com";
      url = "amqp://acme.com/vhost";
      url = "mqtt://broker.acme.com";
      url = "imap://mail.acme.com";
      url = "pop3://mail.acme.com";
      url = "nntp://news.acme.com";
      url = "sip://acme.com";
      url = "stomp://acme.com";
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
		},
	},
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      url = "ws://acme.com"; // Using ws protocol is insecure. Use wss instead.
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol"},
		},
	},
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      url = "smtp://mail.acme.com"; // Using smtp protocol is insecure. Use smtps instead.
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol"},
		},
	},
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      url = "mqtt://broker.acme.com"; // Using mqtt protocol is insecure. Use mqtts instead.
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol"},
		},
	},
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      var Client = require('ftp');
      var c = new Client();
      c.connect({
        'secure': false
      });
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol", Line: 4, Column: 7, EndLine: 4, EndColumn: 16},
		},
	},
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      const nodemailer = require("nodemailer");

      let transporter = nodemailer.createTransport({
        secure: false,
        requireTLS: false,
        port: 1234
      });
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol"},
		},
	},
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      require('telnet-client');
      import * as telnet from 'telnet-client';
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
		},
	},
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      url = "http://someUrl.com?url=test.com";
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol"},
		},
	},
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      // test.com is a real public domain, not a reserved TLD
      url = "http://test.com";
      url = "http://someSubdomain.test.com";
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
		},
	},
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      // Safe-host-as-prefix attacks must not be allowed through
      url = "http://localhost.evil.com";
      url = "http://127.0.0.1.evil.com";
      url = "http://169.254.169.254.evil.com";
      url = "http://metadata.google.internal.evil.com";
      url = "http://www.w3.org.evil.com/x";
      url = "http://schema.org.evil.com/Person";

      // JS-2368: same attack against the newly-added namespace authorities
      url = "http://cyclonedx.org.evil.com/schema/bom-1.5.schema.json";
      url = "http://snomed.info.evil.com/sct";
      url = "http://adlnet.gov.evil.com/expapi/verbs/completed";
      url = "http://jabber.org.evil.com/protocol/muc";
      url = "http://etherx.jabber.org.evil.com/streams";
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
		},
	},
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      // jabber.org is a live public XMPP server: only its /protocol/ and /features/ XEP
      // namespaces are exempt, real endpoints on that host stay reported
      url = "http://jabber.org/http-bind";
      url = "http://jabber.org:5280/http-bind";
      url = "http://jabber.org";
      // the path prefixes are anchored on the trailing slash
      url = "http://jabber.org/features";
      // A port placeholder prevents matching the shared full-URL prefix
      url = "http://jabber.org:${port}/protocol/muc";
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
		},
	},
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      url = "http://someSubdomain.xmlns.com";
      url = "http://someUrl.com?url=xmlns.com";
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
		},
	},
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      url = 'http://' + something;
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol"},
		},
	},
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      url = "http://0001::1";
      url = "http://dead:beef::1";
      url = "http://::dead:beef:1";
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
		},
	},
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      url = "http://::1"; // Noncompliant — malformed IPv6 URL (brackets required: http://[::1])
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol"},
		},
	},
	{
		FileName: "repro.js",
		TSConfig: "./tsconfig.checkJs.json",
		Code: `
      import * as ses from '@aws-sdk/client-ses';
      import * as fakeSes from 'fake-client-ses';
      import nodemailer from 'nodemailer';

      const sesClient = new ses.SES({ region: AWS_REGION });
      const fakeSesClient = new fakeSes.SES({ region: AWS_REGION });

      nodemailer.createTransport({
        SES: undefined,
      });

      nodemailer.createTransport({
        SES: {
          ses: sesClient,
        },
      });
      
      nodemailer.createTransport({
        SES: {
          ses: fakeSesClient,
        },
      });

      nodemailer.createTransport({
        SES: {
          aws: ses,
        },
      });

      nodemailer.createTransport({
        SES: {
          aws: fakeSes,
        },
      });

      nodemailer.createTransport({
        SES: {
          ses: undefined,
          aws: ses,
        },
      });

      nodemailer.createTransport({
        SES: {
          ses: sesClient,
          aws: undefined,
        },
      });
      `,
		Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
			{MessageId: "insecureProtocol"},
		},
	},
}
