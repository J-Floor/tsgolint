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
// Go translation of SonarJS rules/S5843/config.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5843/javascript
//
// DIVERGENCES:
//   - The TS options are an array holding one object ([{ threshold }]); the Go
//     options are that object. A missing or null threshold means the default
//     (20, applied in the rule), an explicit 0 is kept: the TS uses `??`.

package regex_complexity

// RegexComplexityOptions are the rule options (config.ts `fields`).
type RegexComplexityOptions struct {
	// The maximum authorized complexity (default 20).
	Threshold *int `json:"threshold"`
}
