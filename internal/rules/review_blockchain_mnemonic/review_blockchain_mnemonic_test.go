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
// Go translation of SonarJS rules/S7639/cb.test.ts and rules/S7639/cb.fixture.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The comment-based fixture is ported as one invalid case holding the whole
//     file; each `// Noncompliant {{...}}` marker becomes one error with its Line.
//     The fixture has no caret lines, so no columns are given.
//   - The message text ("Revoke and change this seed phrase, as it is compromised.")
//     is checked through the snapshot; the Go tester matches on message id.

package review_blockchain_mnemonic

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestReviewBlockchainMnemonic(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &ReviewBlockchainMnemonicRule, []rule_tester.ValidTestCase{}, []rule_tester.InvalidTestCase{
		{
			Code: `import { Wallet, HDNodeWallet } from 'ethers';
import { mnemonicToAccount } from 'viem/accounts';
import TronWeb from 'tronweb';

// Variable used instead of hardcoded string
const seedPhrase = process.env.SEED_PHRASE;
const wallet = Wallet.fromPhrase(seedPhrase);

// Function call result used
const wallet = Wallet.fromPhrase(getSeedPhrase());

// No arguments passed
const wallet = Wallet.fromPhrase();

// Template literal with expression
const account = mnemonicToAccount(` + "`" + `${getPhrase()}` + "`" + `);

// Ethers with hardcoded string literal
const wallet = Wallet.fromPhrase("Round Outgoing Yanni Gripped Buoyant Iodine Victoriously"); // Noncompliant {{Revoke and change this seed phrase, as it is compromised.}}

// Viem with hardcoded string
const account = mnemonicToAccount('test test test test test test test test test test test junk'); // Noncompliant {{Revoke and change this seed phrase, as it is compromised.}}

// TronWeb with hardcoded string
const wallet = TronWeb.fromMnemonic("candy sugar pudding cream honey rich smooth crumble sweet treat"); // Noncompliant {{Revoke and change this seed phrase, as it is compromised.}}

// Template literal without expressions
const wallet = Wallet.fromPhrase(` + "`" + `abandon abandon abandon abandon abandon abandon abandon abandon about` + "`" + `); // Noncompliant {{Revoke and change this seed phrase, as it is compromised.}}

// CommonJS require
const ethers = require('ethers');
const wallet = ethers.HDNodeWallet.fromPhrase("fake test test test test test test test test test test junk"); // Noncompliant {{Revoke and change this seed phrase, as it is compromised.}}

// HDNodeWallet with named import and variable assignment
const mnemonic = 'Pigeons Petted Bushes Effectively Once Krusty Defeated Grapes'; // Noncompliant {{Revoke and change this seed phrase, as it is compromised.}}
const mnemonicWallet = HDNodeWallet.fromPhrase(mnemonic);
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "reviewBlockchainSeedPhrase", Line: 19},
				{MessageId: "reviewBlockchainSeedPhrase", Line: 22},
				{MessageId: "reviewBlockchainSeedPhrase", Line: 25},
				{MessageId: "reviewBlockchainSeedPhrase", Line: 28},
				{MessageId: "reviewBlockchainSeedPhrase", Line: 32},
				{MessageId: "reviewBlockchainSeedPhrase", Line: 35},
			},
		},
	})
}
