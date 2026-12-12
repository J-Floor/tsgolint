// Port of J-OS's convex/no-collect-in-mutation (apps/web/eslint/noCollectInMutation.js).
package no_collect_in_mutation

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoCollectInMutation(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &NoCollectInMutationRule, []rule_tester.ValidTestCase{
		{Code: `query({ args: {}, handler: async (ctx) => ctx.db.query("perks").collect() });`},
		{Code: `internalQuery({ handler: async (ctx) => ctx.db.query("perks").collect() });`},
		{Code: `mutation({ handler: async (ctx) => ctx.db.query("perks").withIndex("by_x", (r) => r.eq("x", 1)).take(10) });`},
		{Code: `async function helper(ctx) { return ctx.db.query("perks").collect(); }`},
		// A query inside a file of mutations is still a query, even nested in
		// an ordinary object's handler.
		{Code: `export const save = mutation({ handler: async () => null });
		export const list = query({ handler: async (ctx) => { const job = { handler: async () => ctx.db.query("perks").collect() }; return job.handler(); } });`},
		// The nearest builder decides: a query built inside a mutation is a query.
		{Code: `mutation({ handler: async () => { const list = query({ handler: async (ctx) => ctx.db.query("perks").collect() }); return list; } });`},
		{Code: `httpAction(async (ctx) => ctx.db.query("perks").collect());`},
		{Code: `can("view").the("Tasks").asQuery({ handler: async (c) => { await c.db.query("t").collect(); } });`},
		// An ordinary object's handler outside any builder is not a mutation.
		{Code: `const job = { handler: async (ctx) => ctx.db.query("perks").collect() };`},
		{Code: `gatedInHandler.asQuery({ handler: async (c) => { await c.db.query("t").collect(); } });`},
		{Code: `publicEndpoint.asAction({ handler: async (c) => { await c.db.query("t").collect(); } });`},
		// A role builder is no longer a Convex builder: forBoard.mutation is an ordinary call.
		{Code: `forBoard.mutation({ handler: async (c) => { await c.db.query("t").collect(); } });`},
		// The permissionBuilder option replaces the default name.
		{Code: `can("manage").the("Tasks").asMutation({ handler: async (c) => { await c.db.query("t").collect(); } });`, Options: rule_tester.OptionsFromJSON[NoCollectInMutationOptions](`{"permissionBuilder":"grant"}`)},
		// valid: the old chain method is no longer a builder, so its handler is not a mutation's.
		{Code: `can("manage").the("Tasks").mutation({ handler: async (c) => { await c.db.query("t").collect(); } });`},
		// valid: an option map replaces the default names.
		{Code: `can("manage").the("Tasks").asMutation({ handler: async (c) => { await c.db.query("t").collect(); } });`, Options: rule_tester.OptionsFromJSON[NoCollectInMutationOptions](`{"chainMethods":{"query":"q","mutation":"m","action":"a"}}`)},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   `can("manage").the("Tasks").asMutation({ handler: async (c) => { await c.db.query("t").collect(); } });`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unbounded"}},
		},
		{
			// An ordinary object's handler inside a mutation does not end the
			// walk: the mutation's handler is what decides.
			Code:   `mutation({ handler: async (ctx) => { const job = { handler: async () => ctx.db.query("perks").collect() }; return job.handler(); } });`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unbounded"}},
		},
		{
			Code:   `mutation({ args: {}, handler: async (ctx) => ctx.db.query("perks").collect() });`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unbounded"}},
		},
		{
			Code:   `internalMutation({ handler: async (ctx) => { const rows = await ctx.db.query("perks").collect(); return rows; } });`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unbounded"}},
		},
		{
			Code:   `internalMutation({ handler: async (ctx, { ids }) => Promise.all(ids.map(async () => ctx.db.query("perks").collect())) });`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unbounded"}},
		},
		{
			Code:   `mutation({ get handler() { return x.collect(); } });`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unbounded"}},
		},
		{
			Code:   `mutation({ set handler(v) { x.db.query("t").collect(); } });`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unbounded"}},
		},
		{
			Code:   `mutation({ [handler]: async (ctx) => ctx.db.query("t").collect() });`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unbounded"}},
		},
		{
			Code:   `mutation({ get ["handler"]() { return ctx.db.query("t").collect(); } });`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unbounded"}},
		},
		{
			Code:   `mutation({ async ["handler"](ctx) { return ctx.db.query("t").collect(); } });`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unbounded"}},
		},
		{
			Code:   `mutation({ ["handler"]: async (ctx) => ctx.db.query("t").collect() });`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unbounded"}},
		},
		{
			Code:   `gatedInHandler.asMutation({ handler: async (c) => { await c.db.query("t").collect(); } });`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unbounded"}},
		},
		{
			Code:   `publicEndpoint.asMutation({ handler: async (c) => { await c.db.query("t").collect(); } });`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unbounded"}},
		},
		{
			// invalid: the option map names the mutation method.
			Code:    `can("manage").the("Tasks").m({ handler: async (c) => { await c.db.query("t").collect(); } });`,
			Options: rule_tester.OptionsFromJSON[NoCollectInMutationOptions](`{"chainMethods":{"query":"q","mutation":"m","action":"a"}}`),
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "unbounded"}},
		},
		{
			Code:    `grant("manage").the("Tasks").asMutation({ handler: async (c) => { await c.db.query("t").collect(); } });`,
			Options: rule_tester.OptionsFromJSON[NoCollectInMutationOptions](`{"permissionBuilder":"grant"}`),
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "unbounded"}},
		},
	})
}
