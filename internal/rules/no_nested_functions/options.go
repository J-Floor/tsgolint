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
// Go translation of SonarJS rules/S2004/config.ts and the schema in meta.ts
// (master @ 7d097df4).
//
// DIVERGENCES:
//   - The TS options are an array with one object; the Go rule receives that
//     object (as the other tsgolint rules do).

package no_nested_functions

import "github.com/go-json-experiment/json"

// defaultThreshold is DEFAULT_THRESHOLD.
const defaultThreshold = 5

type NoNestedFunctionsOptions struct {
	// Maximum depth of allowed nested functions.
	Threshold int `json:"threshold,omitempty"`
}

// UnmarshalJSON implements json.Unmarshaler.
func (j *NoNestedFunctionsOptions) UnmarshalJSON(value []byte) error {
	var raw map[string]interface{}
	if err := json.Unmarshal(value, &raw); err != nil {
		return err
	}
	type Plain NoNestedFunctionsOptions
	var plain Plain
	if err := json.Unmarshal(value, &plain); err != nil {
		return err
	}
	if v, ok := raw["threshold"]; !ok || v == nil {
		plain.Threshold = defaultThreshold
	}
	*j = NoNestedFunctionsOptions(plain)
	return nil
}
