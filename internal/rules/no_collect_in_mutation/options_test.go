package no_collect_in_mutation

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// panicMessage runs f and returns what it panicked with, or "" when it did not panic.
func panicMessage(f func()) (message string) {
	defer func() {
		if r := recover(); r != nil {
			message = fmt.Sprint(r)
		}
	}()
	f()
	return ""
}

// A partial chainMethods map overrides only the kinds it names.
func TestBuilderNamesOverlaysDefaults(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		opts   NoCollectInMutationOptions
		kindOf map[string]string
	}{
		{
			name:   "partial map keeps the default asMutation and asAction",
			opts:   NoCollectInMutationOptions{ChainMethods: map[string]string{"query": "q"}},
			kindOf: map[string]string{"q": "query", "asMutation": "mutation", "asAction": "action"},
		},
		{
			name:   "no map gives the J-OS defaults",
			opts:   NoCollectInMutationOptions{},
			kindOf: map[string]string{"asQuery": "query", "asMutation": "mutation", "asAction": "action"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := builderNames(tc.opts).kindOf
			if !reflect.DeepEqual(got, tc.kindOf) {
				t.Errorf("kindOf = %v, want %v", got, tc.kindOf)
			}
		})
	}
}

// A bad chainMethods panics with a message that names the problem.
func TestBuilderNamesPanicsOnBadChainMethods(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		opts    NoCollectInMutationOptions
		message string
	}{
		{
			name:    "unknown kind panics",
			opts:    NoCollectInMutationOptions{ChainMethods: map[string]string{"mutate": "m"}},
			message: `no-collect-in-mutation: unknown chainMethods kind "mutate"`,
		},
		{
			name:    "two kinds on one method panic",
			opts:    NoCollectInMutationOptions{ChainMethods: map[string]string{"mutation": "asAction"}},
			message: `no-collect-in-mutation: chainMethods maps "asAction" to two kinds`,
		},
		{
			name:    "empty method panics",
			opts:    NoCollectInMutationOptions{ChainMethods: map[string]string{"mutation": ""}},
			message: `no-collect-in-mutation: chainMethods kind "mutation" has an empty method`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := panicMessage(func() { builderNames(tc.opts) }); got != tc.message {
				t.Errorf("panic = %q, want %q", got, tc.message)
			}
		})
	}
}

// The old array shape of chainMethods fails to unmarshal, so an outdated config fails loudly.
func TestOptionsRejectOldArrayShape(t *testing.T) {
	t.Parallel()
	var options any
	if err := json.Unmarshal([]byte(`{"chainMethods":["query"]}`), &options); err != nil {
		t.Fatalf("decoding test options: %v", err)
	}
	got := panicMessage(func() {
		utils.UnmarshalOptions[NoCollectInMutationOptions](options, "no-collect-in-mutation")
	})
	if !strings.Contains(got, "no-collect-in-mutation") {
		t.Errorf("panic = %q, want it to contain %q", got, "no-collect-in-mutation")
	}
}
