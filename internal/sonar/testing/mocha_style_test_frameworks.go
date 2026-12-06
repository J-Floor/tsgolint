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
// Go translation of SonarJS rules/helpers/testing/mocha-style-test-frameworks.ts at
// commit 7d097df4.
// Ported symbols: TEST_FUNCTION_NAMES only (the only symbol S5845 / S9072 reach).
//
// DIVERGENCES:
//   none known

package sonartesting

// TestFunctionNames is the Go form of `TEST_FUNCTION_NAMES`. Treat it as read-only.
var TestFunctionNames = []string{"it", "specify", "test"}
