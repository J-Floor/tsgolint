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
// Go translation of SonarJS rules/S2310/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - unit.test.ts uses DefaultParserRuleTester (no type information). tsgolint
//     always has types; the rule does not use them, so every case runs on a
//     JavaScript file (repro.js, tsconfig.checkJs.json) with unchanged expectations.
//   - Messages are not asserted by the Go rule tester (they are written to the
//     snapshot), nor are the sonarRuntime secondary locations. The expected
//     secondary locations (SonarJS encoding: 1-based line, 0-based column) are:
//     case 1: {"Counter variable update", line 2, column 38-39};
//     case 5: {"Counter variable update", line 4, column 28-29};
//     case 9: line 4 -> (line 3, column 32-33); line 5 -> (line 3, column 32-33)
//     and (line 4, column 39-40).
//   - Errors given as a bare `errors: N` become N entries with the message id
//     "message" (the rule-local id of the single message).
//   - The cases' explanatory comments are not carried over.

package updated_loop_counter

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestUpdatedLoopCounterRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &UpdatedLoopCounterRule, []rule_tester.ValidTestCase{
		{
			Code: `
      let fl = false;

      for (; i < m && !fl; i++) {
        fl = true;   // Compliant
        m = 10;      // Compliant
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      // for-of loop with iterator variable reassignment to refresh object reference
      function processItems(items, updates) {
        const results = [];

        for (let item of items) {
          // Get updated version of item if available
          const updated = updates.get(item.id);
          if (updated) {
            item = updated; // Compliant: Reassignment is safe in for-of loop
          }
          results.push(item);
        }

        return results;
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      // for-in loop with key transformation via reassignment
      function processObjectKeys(obj) {
        const results = [];

        for (let key in obj) {
          // Normalize key by removing prefix
          if (key.startsWith('_')) {
            key = key.slice(1); // Compliant: Reassignment is safe in for-in loop
          }
          results.push(key);
        }

        return results;
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      // for-of loop with trait transformation via method call
      function resolveTraits(traits) {
        for (let trait of traits) {
          if (trait.state === 'pending') {
            // Transform trait to resolved state
            trait = trait.toResolved(null, []); // Compliant: Safe reassignment in for-of
          }
          console.log(trait.state);
        }
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function updateProfiles(allProfiles, updated) {
        const profiles = [];
        for (let profile of allProfiles) {
          if (!profile.isDefault) {
            profile = updated.find(p => profile.id === p.id) || profile;
          }
          profiles.push(profile);
        }
        return profiles;
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      // Real-world pattern from jshint: iterating tokens and transforming key to value
      function processTokens(tokens) {
        for (var t in tokens) {
          if (tokens.hasOwnProperty(t)) {
            t = tokens[t]; // Compliant: key-to-value reassignment in for-in is safe
            if (t.id) {
              console.log(t.id);
            }
          }
        }
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function processOpcodes(opcodes) {
        for (let i = 0; i < opcodes.length; i++) {
          const opcode = opcodes[i];
          if (opcode < 0) {
            console.log('simple:', opcode);
          } else {
            const param1 = opcodes[++i]; // Compliant: pre-increment skip-ahead
            const param2 = opcodes[++i]; // Compliant: pre-increment skip-ahead
            console.log('complex:', opcode, param1, param2);
          }
        }
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function containsSpace(value, escapeChar) {
        for (let i = 0; i < value.length; i++) {
          const ch = value[i];
          if (ch === escapeChar) {
            i++; // Compliant: post-increment skip-ahead after escape char
          } else if (ch === ' ') {
            return true;
          }
        }
        return false;
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function collectOutputText(viewModels) {
        const outputText = [];
        for (let i = 0; i < viewModels.length; i++) {
          const vm = viewModels[i];
          const { streamCount } = vm;
          if (streamCount > 1) {
            i += streamCount - 1; // Compliant: compound assignment batch skip-ahead
          }
          outputText.push(vm.outputs[0]?.data ?? '');
        }
        return outputText;
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function isCopyOrRename(status) {
        return /^[RC]/.test(status);
      }
      function parseGitLogNumstat(lines, files) {
        let numStatIndex = 0;
        for (let i = 0; i < lines.length; i++) {
          const line = lines[i];
          const match = /^(\d+|-)\t(\d+|-)\t/.exec(line);
          if (match) {
            if (isCopyOrRename(files[numStatIndex]?.status ?? '')) {
              i += 2; // Compliant: skip old path and new path lines
            }
            numStatIndex++;
          }
        }
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function processReverse(items) {
        for (let i = items.length - 1; i >= 0; i--) {
          if (items[i] === 'skip') {
            i--; // Compliant: post-decrement skip-back
          }
        }
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function processWithPreDecrement(items) {
        for (let i = items.length - 1; i >= 0; i--) {
          if (items[i] === 'multi') {
            const prev = items[--i]; // Compliant: pre-decrement for consuming previous
            console.log(prev);
          }
        }
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function processWithCompoundDecrement(items, skipCount) {
        for (let i = items.length - 1; i >= 0; i--) {
          if (items[i] === 'batch') {
            i -= skipCount; // Compliant: compound subtraction skip-back
          }
        }
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function removeEmptyItems(items) {
        for (let i = 0; i < items.length; i++) {
          if (!items[i]) {
            items.splice(i, 1);
            i--; // Compliant: post-decrement after splice to maintain valid index
          }
        }
        return items;
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function cleanTokens(token) {
        for (var i = 1; i < token.data.length; i++) {
          if (!token.data[i].nodeName) {
            token.data.splice(i--, 1); // Compliant: inline decrement in splice argument
          }
        }
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function moveLines(ranges, dir) {
        for (var i = 0; i < ranges.length; i++) {
          var first = ranges[i];
          while (++i < ranges.length) { // Compliant: pre-increment in while condition
            var sub = ranges[i];
            if (sub.first > first.last + 1) break;
          }
          i--; // Compliant: adjust after while loop
        }
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function replaceElement(arr, index, newNode, removeCount) {
        arr[index++] = newNode; // Compliant: post-increment in array index
        for (var j = index; j < arr.length; j++) {
          arr[j] = arr[j + removeCount - 1];
        }
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function encodeSurrogatePairs(string) {
        var result = '';
        for (var i = 0; i < string.length; i++) {
          var char = string.charCodeAt(i);
          if (char >= 0xD800 && char <= 0xDBFF) {
            var nextChar = string.charCodeAt(i + 1);
            if (nextChar >= 0xDC00 && nextChar <= 0xDFFF) {
              result += encodeHex((char - 0xD800) * 0x400 + nextChar - 0xDC00 + 0x10000);
              i++; // Compliant: skip the low surrogate already processed
              continue;
            }
          }
          result += string[i];
        }
        return result;
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function drawPath(ctx, coords) {
        for (var i = 0; i < coords.length; i++) {
          var x = coords[i];
          var y = coords[++i]; // Compliant: pre-increment to read y coordinate
          ctx.lineTo(x, y);
        }
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function processMatrix(matrix) {
        for (var i = 0; i < matrix.length; i++) {
          for (var j = 0; j < matrix[i].length; j++) {
            if (matrix[i][j] === 'skip') {
              i++; // Compliant: intentional skip-ahead in nested loop body
              break;
            }
          }
        }
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function processBatches(items, batchSize) {
        for (var i = 0; i < items.length; i++) {
          for (var j = 0; j < batchSize && i + j < items.length; j++) {
            process(items[i + j]);
          }
          i += batchSize - 1; // Compliant: compound assignment skip-ahead after nested loop
        }
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function removeMatchingItems(items, predicate) {
        for (let i = 0; i < items.length; i++) {
          if (predicate(items[i])) {
            items.splice(i, 1);
            i = i - 1; // Compliant: compensating for splice index shift
          }
        }
        return items;
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function deduplicateSorted(arr) {
        for (let i = 1; i < arr.length; i++) {
          if (arr[i] === arr[i - 1]) {
            arr.splice(i, 1);
            i = 0; // Compliant: restart scan after removing duplicate
          }
        }
        return arr;
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function flattenNestedGroups(groups) {
        for (let i = 0; i < groups.length; i++) {
          const group = groups[i];
          if (group.children && group.children.length > 0) {
            const children = group.children;
            groups.splice(i, 1);
            for (let j = 0; j < children.length; j++) {
              groups.splice(i + j, 0, children[j]);
            }
            i = i + children.length - 1; // Compliant: skip past inserted children
          }
        }
        return groups;
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function findMovesInArrayComparison(left, right, limitFailedCompares) {
        if (left.length && right.length) {
          var failedCompares, l, r;
          for (failedCompares = l = 0; (!limitFailedCompares || failedCompares < limitFailedCompares) && left[l]; ++l) {
            for (r = 0; right[r]; ++r) {
              if (left[l].value === right[r].value) {
                right.splice(r, 1);
                failedCompares = r = 0; // Compliant: reset after splice removes matched item
                break;
              }
            }
            failedCompares += r;
          }
        }
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      function removeAndTrack(items, predicate) {
        for (let i = 0; i < items.length; i++) {
          if (predicate(items[i])) {
            const removed = items.splice(i, 1);
            console.log('removed:', removed);
            i = i - 1; // Compliant: compensating for splice index shift
          }
        }
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
        for (var i = 0, j = 2; i < 5; i++) {
          i = 5;      // Noncompliant
          j = 5;      // compliant, not in update section
        }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 3, Column: 11, EndColumn: 12}},
		},
		{
			Code: `
        for (var i; i < 5; i++) {
          i = 5;     // Noncompliant
        }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "message"}},
		},
		{
			Code: `
        var i;
        i = 0;
        for (; i < 5; i++) {
          i = 5;     // Noncompliant
        }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "message"}},
		},
		{
			Code: `
        var k, t, l, m;
        for (k = 0, t = 6, l = 2; k < 5; k++) {
          k = 5;      // Noncompliant
          l = 5;      // Compliant
        }

        for (m = 0; m < 5; m++) {
          m = 5;      // Noncompliant
        }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 4}, {MessageId: "message", Line: 9}},
		},
		{
			Code: `
        var x = 5;

        for (x += 2; x < 5; x++) {
          x = 5;      // Noncompliant
        }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 5}},
		},
		{
			Code: `
      let i = 0, j = 0, k = 0;
      for (;; ++i, j--, k++) {
        i = 5; // Noncompliant: simple assignment
        j = 5; // Noncompliant: simple assignment
        k = 5; // Noncompliant: simple assignment
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "message"}, {MessageId: "message"}, {MessageId: "message"}},
		},
		{
			Code: `
      for (var x = foo(); ; x=next()) {
        x = next(); // Noncompliant
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "message"}},
		},
		{
			Code: `
      function description_sample_code() {
        var names = [ "Jack", "Jim", "", "John" ];
        for (var i = 0; i < names.length; i++) {
          if (!names[i]) {
            i = names.length;       // Noncompliant
          } else {
            console.log(names[i]);
          }
        }

        i = 42;  // Compliant, out of loop

        for (var name of names) {
          if (!name) {
            break;
          } else {
            console.log(name);
          }
        }

      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 6}},
		},
		{
			Code: `
      function used_several_times(obj) {
        for (var i = 0; i < 10; i++) {
          for (var j = 0; j < 10; j++, i++) {  // Noncompliant
            i = 10;    // Noncompliant x2
          }
        }
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 4, Column: 40}, {MessageId: "message", Line: 5, Column: 13}, {MessageId: "message", Line: 5, Column: 13}},
		},
		{
			Code: `
      for (var i = 0; i < 10; i++) {
        for (var j = 0; j < 5; j++, i += 2) {  // Noncompliant
          console.log(i, j);
        }
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 3}},
		},
		{
			Code: `
      for (var i = 0; i < 10; i++) {
        for (var j = 0; j < 5; j++) {
          i = j; // Noncompliant: simple assignment in nested loop body
        }
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 4}},
		},
		{
			Code: `
      function removeIfMatching(items, predicate) {
        for (let i = 0; i < items.length; i++) {
          if (predicate(items[i])) {
            items.splice(i, 1);
          }
          i = i - 1; // Noncompliant: runs unconditionally, not just when splice happened
        }
        return items;
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 7}},
		},
		{
			Code: `
      function keepOrRemove(items, predicate) {
        for (let i = 0; i < items.length; i++) {
          if (!predicate(items[i])) {
            console.log('keeping', items[i]);
          } else {
            items.splice(i, 1);
          }
          i = i - 1; // Noncompliant: runs unconditionally
        }
        return items;
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 9}},
		},
		{
			Code: `
      function removeSingleStatement(items, predicate) {
        for (let i = 0; i < items.length; i++) {
          if (predicate(items[i])) items.splice(i, 1);
          i = i - 1; // Noncompliant: runs unconditionally
        }
        return items;
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 5}},
		},
		{
			Code: `
      function keepOrRemoveSingleStatement(items, predicate) {
        for (let i = 0; i < items.length; i++) {
          if (!predicate(items[i])) console.log('keeping');
          else items.splice(i, 1);
          i = i - 1; // Noncompliant: runs unconditionally
        }
        return items;
      }
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 6}},
		},
	})
}
