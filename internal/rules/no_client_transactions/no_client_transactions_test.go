package no_client_transactions

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
)

// fixturesDir is the project the cases are linted in. Globs match paths
// relative to the root option, which the tests set to this folder.
func fixturesDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "testdata", "fixtures")
}

func options() NoClientTransactionsOptions {
	return NoClientTransactionsOptions{
		Root:            fixturesDir(),
		ViewFiles:       []string{"view/**"},
		MutationCallees: []string{"mutateAsync", "mutation"},
	}
}

const viewFile = "view/case.tsx"
const otherFile = "domain/case.ts"

func valid(code string) rule_tester.ValidTestCase {
	return rule_tester.ValidTestCase{Code: code, FileName: viewFile, Options: options()}
}

func validIn(code, fileName string) rule_tester.ValidTestCase {
	return rule_tester.ValidTestCase{Code: code, FileName: fileName, Options: options()}
}

func invalid(code string) rule_tester.InvalidTestCase {
	return rule_tester.InvalidTestCase{
		Code:     code,
		FileName: viewFile,
		Options:  options(),
		Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "addBatchMutation"}},
	}
}

func TestNoClientTransactions(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixturesDir(), "tsconfig.json", t, &NoClientTransactionsRule, []rule_tester.ValidTestCase{
		valid("export const load = (ids: string[]) => Promise.all(ids.map((id) => fetch(id)));"),
		valid("export async function save(id: string) { await saver.mutateAsync({ id }); }"),
		validIn("export const saveAll = (ids: string[]) => Promise.all(ids.map((id) => saver.mutateAsync({ id })));", otherFile),
	}, []rule_tester.InvalidTestCase{
		invalid("export const saveAll = (ids: string[]) => Promise.all(ids.map((id) => saver.mutateAsync({ id })));"),
		invalid("export const both = () => Promise.allSettled([first.mutation(x), second.mutation(y)]);"),
		invalid(`export async function saveAll(ids: string[]) {
        await Promise.all(
          ids.map(async (id) => {
            const input = { id };
            return saver.mutateAsync(input);
          })
        );
      }`),
		invalid("export const saveAll = (ids: string[]) => Promise.all(ids.map((id) => mutation(id)));"),
		invalid("export const saveAll = (groups: string[][]) => Promise.all(groups.flatMap((ids) => ids.map((id) => saver.mutateAsync({ id }))));"),
	})
}
