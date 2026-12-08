package no_domain_decisions

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
)

// fixturesDir is the project the cases are linted in. Globs match paths
// relative to the root option, which the tests set to this folder, so the
// globs read `view/**` and `domain/**`.
func fixturesDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "testdata", "fixtures")
}

func options() NoDomainDecisionsOptions {
	return NoDomainDecisionsOptions{
		Root:          fixturesDir(),
		ViewFiles:     []string{"view/**"},
		DomainSources: []string{"domain/**"},
	}
}

const viewFile = "view/case.tsx"
const domainFile = "domain/case.ts"

// viewImports declares the domain values each case compares.
const viewImports = `
import type { Invoice, Lookup, Outcome, Shipment } from "../domain/model.ts";
import type { Order, Tagged } from "../domain/schema.ts";
import type { OrderRow } from "./viewAlias.ts";

declare const invoice: Invoice;
declare const other: Invoice;
declare const shipment: Shipment;
declare const outcome: Outcome;
declare const lookup: Lookup;
declare const order: Order;
declare const row: OrderRow;
void [invoice, other, shipment, outcome, lookup, order, row];
`

func valid(code string) rule_tester.ValidTestCase {
	return rule_tester.ValidTestCase{Code: viewImports + "\n" + code, FileName: viewFile, Options: options()}
}

func invalid(code string) rule_tester.InvalidTestCase {
	return rule_tester.InvalidTestCase{
		Code:     viewImports + "\n" + code,
		FileName: viewFile,
		Options:  options(),
		Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "askTheBackend"}},
	}
}

func TestNoDomainDecisions(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixturesDir(), "tsconfig.json", t, &NoDomainDecisionsRule, []rule_tester.ValidTestCase{
		valid(`export const isParcel = shipment.kind === "parcel";`),
		valid(`export function label(shipment: Shipment): number {
        if (shipment.kind === "parcel") return 1;
        if (shipment.kind === "letter") return 2;
        return 0;
      }`),
		valid(`export const isFirst = (u: Tagged) => u.kind === "first";`),
		valid(`export const sent = ["sent", "paid"].includes(...[invoice.state]);`),
		valid(`export const notOk = outcome.status !== "ok";`),
		valid(`type Tab = "one" | "two";
      declare const tab: Tab;
      export const onFirst = tab === "one";`),
		valid(`type Row = Invoice & { tab: "one" | "two" };
      declare const tabbed: Row;
      export const onFirst = tabbed.tab === "one";`),
		valid(`const LABELS: Record<Invoice["state"], string> = { draft: "Draft", sent: "Sent", paid: "Paid" };
      export const label = LABELS[invoice.state];`),
		valid(`export const same = invoice.state === other.state;`),
		valid(`export const isFirst = invoice.id === "first";`),
		{
			Code: `import type { Invoice } from "./model.ts";
      declare const invoice: Invoice;
      export const isPaid = invoice.state === "paid";`,
			FileName: domainFile,
			Options:  options(),
		},
	}, []rule_tester.InvalidTestCase{
		invalid(`export const isPaid = invoice.state === "paid";`),
		invalid(`export const unpaid = "paid" !== invoice.state;`),
		invalid(`export function describe(): string {
        switch (invoice.state) {
          case "draft":
            return "Not sent";
          default:
            return "Sent";
        }
      }`),
		invalid(`export const sent = ["sent", "paid"].includes(invoice.state);`),
		invalid(`export const isOpen = order.status === "open";`),
		invalid(`export const isOpen = lookup.state === "open";`),
		invalid(`export const isClosed = row.status === "closed";`),
		invalid(`export function isOpenFirst(u: Tagged): boolean {
        if (u.kind !== "first") return false;
        return u.state === "open";
      }`),
	})
}
