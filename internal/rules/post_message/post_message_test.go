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
// Go translation of SonarJS rules/S2819/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The "No issues without types" case (DefaultParserRuleTester) is skipped:
//     tsgolint always provides type information.
//   - `languageOptions` (sourceType, globals) cannot be set per case; they are
//     kept as comments. See the rule's DIVERGENCES for why the results match.
//   - The cases' explanatory comments are not carried over.

package post_message

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestPostMessageRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &PostMessageRule, []rule_tester.ValidTestCase{
		// DefaultParserRuleTester: No issues without types
		// SKIP: the TS rule returns {} without type information; tsgolint always has it, so this reports specifyTarget here.
		{
			Code: `
      var someWindow1 = window.open("url", "name");
      someWindow1.postMessage("message", "*");
            `,
			Skip: true,
		},
		// RuleTester: Origins should be verified during cross-origin communications
		{
			Code: `
      var someWindow1 = window.open("url", "name");
      someWindow1.postMessage("message", "receiver");
            `,
		},
		{
			Code: `
      postMessage("message", "receiver");
            `,
		},
		{
			Code: `
      postMessage("message");
      postMessage("message", "*", "something", "something else");
            `,
		},
		{
			Code: `
      window.addEventListener("message", function(event) {
        if (event.origin !== "http://example.org")
          return;
        console.log(event.data);
      });
            `,
		},
		{
			Code: `
      window.onmessage = function(event) {
        if (event.origin !== "http://example.org")
          return;
        console.log(event.data);
      };
            `,
		},
		{
			Code: `
      function handleMessage(event) {
        if (event.origin !== "http://example.org")
          return;
      }
      globalThis.onmessage = handleMessage;
            `,
		},
		{
			Code: `
      const target = window;
      const handleMessage = event => {
        if (event.origin !== "http://example.org")
          return;
      };
      target.onmessage = handleMessage;
            `,
		},
		{
			Code: `
      const socket = new WebSocket('wss://example.org');
      socket.onmessage = function(event) {
        console.log(event.data);
      };
            `,
		},
		{
			Code: `
      const eventWindowChannel = new WebSocket('wss://example.org');
      eventWindowChannel.onmessage = function(event) {
        console.log(event.data);
      };
            `,
		},
		{
			Code: `
      window.onmessage ??= function(event) {
        console.log(event.data);
      };
      window.onmessage ||= function(event) {
        console.log(event.data);
      };
            `,
		},
		{
			Code: `
      window['onmessage'] = function(event) {
        console.log(event.data);
      };
      const property = 'onmessage';
      window[property] = function(event) {
        console.log(event.data);
      };
            `,
		},
		{
			Code: `
      window.onmessage = null;
      window.onmessage = "not a function";
      window.onmessage = function() {}; // missing event parameter
      window.onmessage = function(...not_an_identifier) {};
            `,
		},
		{
			Code: `
      window.onmessage = function(event) {
        const e = event || event.originalEvent;
        if (e.origin !== "http://example.org")
          return;
        console.log(e.data);
      };
            `,
		},
		{
			Code: `
      const handleMessage = event => {
        if (event.origin !== "http://example.org")
          return;
      };
      window.addEventListener("message", handleMessage);
            `,
		},
		{
			Code: `
      self.onmessage = function(event) {
        console.log(event.data);
      };
            `,
		},
		{
			Code: `
      const target = self;
      target.onmessage = function(event) {
        console.log(event.data);
      };
            `,
		},
		{
			Code: `
      if (typeof window === 'undefined') {
        window = self;
      }
      window.onmessage = function(event) {
        console.log(event.data);
      };
            `,
		},
		{
			Code: `
      function bootstrapWorker() {
        if (typeof window === 'undefined') {
          window = self;
        }
      }
      window.onmessage = function(event) {
        console.log(event.data);
      };
            `,
		},
		{
			Code: `
      define(function (require, exports, module) {
        if (typeof window == "undefined") {
          if (typeof self != "undefined") window = self;
          if (typeof global != "undefined") window = global;
        }
        window.onmessage = function (event) {
          console.log(event.data);
        };
      });
            `,
		},
		// languageOptions: {"sourceType":"script","globals":{"window":"writable","self":"readonly"}}
		{
			Code: `
      if (typeof window === 'undefined') {
        window = self;
      }
      window.onmessage = function(event) {
        console.log(event.data);
      };
            `,
		},
		{
			Code: `
      type WorkerScope = { onmessage: (event: MessageEvent) => void };
      function register(globalThis: WorkerScope) {
        globalThis.onmessage = function(event) {
          console.log(event.data);
        };
      }
            `,
		},
		{
			Code: `
      if (typeof window === 'undefined') {
        window = self;
      }
      window.addEventListener("message", function(event) {
        console.log(event.data);
      });
            `,
		},
		{
			Code: `
      if (typeof window === 'undefined') {
        window = global;
      }
      window.addEventListener("message", function(event) {
        console.log(event.data);
      });
            `,
		},
		{
			Code: `
      define(function (require, exports, module) {
        if (typeof window == "undefined") {
          if (typeof self != "undefined") window = self;
          if (typeof global != "undefined") window = global;
        }
        window.addEventListener("message", function (event) {
          console.log(event.data);
        });
      });
            `,
		},
		{
			Code: `
      window.addEventListener("missing listener");
      window.addEventListener("message", "not a function");
      not_a_win_dow.addEventListener("message", () => {});
      window.addEventListener("message", () => {}); // missing event parameter
      window.addEventListener("message", (...not_an_identifier) => {});
            `,
		},
		{
			Code: `
      window.addEventListener("click", function(event) { // OK: event type is not "message"
        if (event.data !== "http://example.org")
          return;
        console.log(event.data);
      });
            `,
		},
		{
			Code: `
      const processEvent = event => {
        if (event.origin !== "http://example.org") return
      }
      window.addEventListener('message', processEvent);
      `,
		},
		{
			Code: `
      const processEvent = event => {
        if (event.origin !== "http://example.org") return
      }
      window.addEventListener('message', event => processEvent(event));
      `,
		},
		{
			Code: `
      window.addEventListener("message", function(event) {
        if (event.originalEvent.origin !== "http://example.org")
          return;
      });
      `,
		},
		{
			Code: `
      window.addEventListener("message", function(event) {
        if (event.originalEvent.origin === "http://example.org" || event.origin === "http://example.org")
          return;
      });
      `,
		},
		{
			Code: `
      window.addEventListener("message", function(event) {
        const _event = event.originalEvent || event;
        if (_event.origin !== "http://example.org")
          return;
      });
      window.addEventListener("message", function(event) {
        const _event = event || event.originalEvent;
        if (_event.origin !== "http://example.org")
          return;
      });
      `,
		},
		{
			Code: `
      window.addEventListener("message", function(event) {
        var origin =  event.originalEvent.origin || event.origin
        if (origin !== "http://example.org")
          return;
      });
      window.addEventListener("message", function(event) {
        var origin =  event.origin || event.originalEvent.origin
        if (origin !== "http://example.org")
          return;
      });
      `,
		},
		{
			Code: `
      const workerWindow = new WebSocket('wss://example.org');
      workerWindow.addEventListener("message", function(event) {
        console.log(event.data);
      });
            `,
		},
		{
			Code: `
      const workerWindow = new WebSocket('wss://example.org');
      workerWindow.postMessage("message", "*");
            `,
		},
		{
			Code: `
      const worker = new Worker('worker.js');
      worker.addEventListener("message", function(event) {
        console.log(event.data);
      });
            `,
		},
		{
			Code: `
      const { port1 } = new MessageChannel();
      port1.addEventListener("message", function(event) {
        console.log(event.data);
      });
            `,
		},
		{
			Code: `
      const channel = new BroadcastChannel('name');
      channel.addEventListener("message", function(event) {
        console.log(event.data);
      });
            `,
		},
		{
			Code: `
      function send<T extends { postMessage(message: string, origin: string): void }>(target: T) {
        target.postMessage("message", "*");
      }
      send(window);
            `,
		},
	}, []rule_tester.InvalidTestCase{
		// DefaultParserRuleTester: No issues without types
		// RuleTester: Origins should be verified during cross-origin communications
		{
			Code: `
      var someWindow1 = window.open("url", "name");
      someWindow1.postMessage("message", "*");
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "specifyTarget"},
			},
		},
		{
			Code: `
      interface Frame extends Window {}
      declare const frame: Frame;
      frame.postMessage("message", "*");
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "specifyTarget"},
			},
		},
		{
			Code: `
      type W = Window & typeof globalThis;
      declare const target: W;
      target.postMessage("message", "*");
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "specifyTarget"},
			},
		},
		{
			Code: `
      function sendTo<T extends Window>(target: T) {
        target.postMessage("message", "*");
      }
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "specifyTarget"},
			},
		},
		{
			Code: `
      interface Frame extends Window {}
      declare const target: Frame | Worker;
      target.postMessage("message", "*");
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "specifyTarget"},
			},
		},
		{
			Code: `
      interface Tagged { tag: string }
      interface Frame extends Window {}
      declare const target: Frame & Tagged;
      target.postMessage("message", "*");
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "specifyTarget"},
			},
		},
		{
			Code: `
      interface Frame extends Window {}
      declare const frame: Frame;
      frame.addEventListener("message", function(event) {
        console.log(event.data);
      });
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyOrigin"},
			},
		},
		{
			Code: `
      interface FakeWindow { postMessage(message: string, origin: string): void; frames: number }
      declare const fake: FakeWindow;
      fake.postMessage("message", "*");
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "specifyTarget"},
			},
		},
		{
			Code: `
      postMessage("message", "*");
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "specifyTarget"},
			},
		},
		{
			Code: `
      this.postMessage("message", "*");
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "specifyTarget"},
			},
		},
		{
			Code: `
      var someWindow2 = document.getElementById("frameId").contentWindow;
      someWindow2.postMessage("message", "*");
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "specifyTarget"},
			},
		},
		{
			Code: `
      var someWindow3 = window.frames[1];
      someWindow3.postMessage("message", "*");
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "specifyTarget"},
			},
		},
		{
			Code: `
      getWindow().postMessage("message", "*");
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "specifyTarget"},
			},
		},
		{
			Code: `
      window.addEventListener("message", function(event) {
        console.log(event.data);
      });
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyOrigin"},
			},
		},
		{
			Code: `
      window.onmessage = function(event) {
        console.log(event.data);
      };
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyOrigin"},
			},
		},
		{
			Code: `
      function handleMessage(event) {
        console.log(event.data);
      }
      globalThis.onmessage = handleMessage;
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyOrigin"},
			},
		},
		// languageOptions: {"sourceType":"module"}
		{
			Code: `
      const window = self;
      globalThis.onmessage = event => {
        console.log(event.data);
      };
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyOrigin"},
			},
		},
		{
			Code: `
      const target = window;
      const handleMessage = function (event) {
        console.log(event.data);
      };
      target.onmessage = handleMessage;
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyOrigin"},
			},
		},
		{
			Code: `
      const handleMessage = event => {
        console.log(event.data);
      };
      window.addEventListener("message", handleMessage);
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyOrigin"},
			},
		},
		{
			Code: `
      const window = self;
      window.addEventListener("message", function(event) {
        console.log(event.data);
      });
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyOrigin"},
			},
		},
		{
			Code: `
      function eventHandler(event) {
        console.log(event.data);
      }
      window.addEventListener("message", eventHandler);
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyOrigin"},
			},
		},
		{
			Code: `
      window.addEventListener("message", function(event) {
        if (event.data !== "http://example.org")
          return;
        console.log(event.data);
      });
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyOrigin"},
			},
		},
		{
			Code: `
      const eventType = "message";
      window.addEventListener(eventType, function(event) {
        if (event.data !== "http://example.org")
          return;
        console.log(event.data);
      });
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyOrigin"},
			},
		},
		{
			Code: `
      window.addEventListener("message", function(event) {
        var origin =  event.originalEvent.origin || event.origin; // coverage: must be tested
      });
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyOrigin"},
			},
		},
		{
			Code: `
      window.addEventListener("message", function(event) {
        event.originalEvent.origin || event.origin; // coverage: we don't assign this anywhere
      });
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyOrigin"},
			},
		},
	})
}
