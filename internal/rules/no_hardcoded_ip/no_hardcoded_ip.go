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
// Go translation of SonarJS rules/S1313/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S1313/javascript
//
// Third-party code: isIP / isIPv4 / isIPv6 below translate the IPv4Reg and IPv6Reg
// regular expressions of lib/internal/net.js from Node.js, tag v24.23.0
// (https://github.com/nodejs/node/blob/v24.23.0/lib/internal/net.js), which
// `node:net` isIP uses. The regular expressions are RE2-compatible and are
// kept as in Node. Node.js is distributed under the MIT License:
//
//	Copyright Node.js contributors. All rights reserved.
//
//	Permission is hereby granted, free of charge, to any person obtaining a copy
//	of this software and associated documentation files (the "Software"), to
//	deal in the Software without restriction, including without limitation the
//	rights to use, copy, modify, merge, publish, distribute, sublicense, and/or
//	sell copies of the Software, and to permit persons to whom the Software is
//	furnished to do so, subject to the following conditions:
//
//	The above copyright notice and this permission notice shall be included in
//	all copies or substantial portions of the Software.
//
//	THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
//	IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
//	FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
//	AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
//	LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
//	FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS
//	IN THE SOFTWARE.
//
// DIVERGENCES:
//   - ESTree `Literal` with a string value is KindStringLiteral (this includes
//     import sources, property keys, JSX attribute strings and literal types, as in
//     ESTree). A NoSubstitutionTemplateLiteral is a TemplateLiteral and is not visited.
//   - `node:net` isIP is replaced by the local isIP, a translation of Node's
//     regular expressions (Go net.ParseIP accepts a different set of strings).
//     Node's isIPv6 pre-check (length >= 2 and contains ':') is kept.
//   - Number.parseInt of an octal or hexadecimal octet saturates instead of
//     overflowing to a float. Such a value is above 255 either way, so the converted
//     string is never a valid IP and never changes which exception prefix matches.
//   - The single message has id "checkIP" (the TS messageId).

package no_hardcoded_ip

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

var netMaskRegex = regexp.MustCompile(`(^[^/]+)/\d{1,3}$`)
var octalRegex = regexp.MustCompile(`^0[0-7]*$`)
var hexRegex = regexp.MustCompile(`^0[xX][0-9a-fA-F]+$`)

var acceptedIpAddresses = map[string]bool{
	"255.255.255.255": true,
	"::1":             true,
	"::":              true,
	"0:0:0:0:0:0:0:1": true,
	"0:0:0:0:0:0:0:0": true,
}

const ipV4Octets = 4
const ipV4MappedToV6Prefix = "::ffff:0:"

var acceptedIpV6Starts = []string{
	// https://datatracker.ietf.org/doc/html/rfc3849
	"2001:db8:",
}

var acceptedIpV4Starts = []string{
	"127.",
	"0.",
	// avoid FP for OID http://www.oid-info.com/introduction.htm
	"2.5",
	// https://datatracker.ietf.org/doc/html/rfc5737
	"192.0.2.",
	"198.51.100.",
	"203.0.113.",
}

// Node.js lib/internal/net.js (v24.23.0).
const v4Seg = `(?:25[0-5]|2[0-4][0-9]|1[0-9][0-9]|[1-9][0-9]|[0-9])`
const v4Str = `(?:` + v4Seg + `\.){3}` + v4Seg
const v6Seg = `(?:[0-9a-fA-F]{1,4})`

var ipv4Reg = regexp.MustCompile(`^` + v4Str + `$`)
var ipv6Reg = regexp.MustCompile(`^(?:` +
	`(?:` + v6Seg + `:){7}(?:` + v6Seg + `|:)|` +
	`(?:` + v6Seg + `:){6}(?:` + v4Str + `|:` + v6Seg + `|:)|` +
	`(?:` + v6Seg + `:){5}(?::` + v4Str + `|(?::` + v6Seg + `){1,2}|:)|` +
	`(?:` + v6Seg + `:){4}(?:(?::` + v6Seg + `){0,1}:` + v4Str + `|(?::` + v6Seg + `){1,3}|:)|` +
	`(?:` + v6Seg + `:){3}(?:(?::` + v6Seg + `){0,2}:` + v4Str + `|(?::` + v6Seg + `){1,4}|:)|` +
	`(?:` + v6Seg + `:){2}(?:(?::` + v6Seg + `){0,3}:` + v4Str + `|(?::` + v6Seg + `){1,5}|:)|` +
	`(?:` + v6Seg + `:){1}(?:(?::` + v6Seg + `){0,4}:` + v4Str + `|(?::` + v6Seg + `){1,6}|:)|` +
	`(?::(?:(?::` + v6Seg + `){0,5}:` + v4Str + `|(?::` + v6Seg + `){1,7}|:))` +
	`)(?:%[0-9a-zA-Z\-.:]{1,})?$`)

func isIPv4(s string) bool {
	return ipv4Reg.MatchString(s)
}

func isIPv6(s string) bool {
	// IPv6 always contains ':'. Skip the regex for IPv4 and hostnames.
	if len(s) < 2 || !strings.Contains(s, ":") {
		return false
	}
	return ipv6Reg.MatchString(s)
}

// isIP returns 4, 6 or 0, as Node's net.isIP.
func isIP(s string) int {
	if isIPv4(s) {
		return 4
	}
	if isIPv6(s) {
		return 6
	}
	return 0
}

func buildCheckIPMessage(ip string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "checkIP",
		Description: "Make sure using a hardcoded IP address " + ip + " is safe here.",
	}
}

var NoHardcodedIpRule = rule.Rule{
	Name: "no-hardcoded-ip",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindStringLiteral: func(node *ast.Node) {
				value := node.Text()
				ip := value
				result := netMaskRegex.FindStringSubmatch(value)
				if result != nil {
					ip = result[1]
				}
				if (!isException(ip) && isIP(ip) != 0) || isIPV4OctalOrHex(ip) {
					ctx.ReportNode(node, buildCheckIPMessage(value))
				}
			},
		}
	},
}

// parseIntSaturating is Number.parseInt(digits, radix) on a string already
// validated as digits of the radix; it saturates instead of losing precision.
func parseIntSaturating(digits string, radix int) int64 {
	const limit = int64(1) << 40
	var n int64
	for _, c := range digits {
		var d int
		switch {
		case c >= '0' && c <= '9':
			d = int(c - '0')
		case c >= 'a' && c <= 'f':
			d = int(c-'a') + 10
		default:
			d = int(c-'A') + 10
		}
		n = n*int64(radix) + int64(d)
		if n > limit {
			return limit
		}
	}
	return n
}

func isIPV4OctalOrHex(ip string) bool {
	digits := strings.Split(ip, ".")
	if len(digits) != ipV4Octets {
		return false
	}
	decimalDigits := []string{}
	for _, digit := range digits {
		var n int64
		if octalRegex.MatchString(digit) {
			n = parseIntSaturating(digit, 8)
		} else if hexRegex.MatchString(digit) {
			n = parseIntSaturating(digit[2:], 16)
		} else {
			return false
		}
		decimalDigits = append(decimalDigits, strconv.FormatInt(n, 10))
	}
	convertedIp := decimalDigits[0] + "." + decimalDigits[1] + "." + decimalDigits[2] + "." + decimalDigits[3]
	return !isException(convertedIp) && isIP(convertedIp) != 0
}

func isException(ip string) bool {
	for _, prefix := range acceptedIpV6Starts {
		if strings.HasPrefix(ip, prefix) {
			return true
		}
	}
	for _, prefix := range acceptedIpV4Starts {
		if strings.HasPrefix(ip, ipV4MappedToV6Prefix+prefix) || strings.HasPrefix(ip, prefix) {
			return true
		}
	}
	return acceptedIpAddresses[ip]
}
