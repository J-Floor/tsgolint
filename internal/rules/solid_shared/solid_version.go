package solid_shared

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
)

// SolidVersion is a Solid major version, as eslint-plugin-solid reads it from
// settings.solid.version. It is given as a number, or as a string such as "2.0"
// which is read by its leading digits, as parseInt does. Anything else is 0,
// which is no version.
type SolidVersion int

// UnmarshalJSON implements json.Unmarshaler.
func (v *SolidVersion) UnmarshalJSON(value []byte) error {
	*v = 0
	var number float64
	if err := json.Unmarshal(value, &number); err == nil {
		if number == math.Trunc(number) && number > 0 {
			*v = SolidVersion(number)
		}
		return nil
	}
	var text string
	if err := json.Unmarshal(value, &text); err != nil {
		return err
	}
	digits := text[:len(text)-len(strings.TrimLeft(text, "0123456789"))]
	if major, err := strconv.Atoi(digits); err == nil && major > 0 {
		*v = SolidVersion(major)
	}
	return nil
}
