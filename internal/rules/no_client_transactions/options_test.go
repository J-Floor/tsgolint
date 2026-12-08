package no_client_transactions

import "testing"

// Port of the JS options tests: an empty list is refused, a non-empty pair is accepted.
func TestOptionsRefuseEmptyLists(t *testing.T) {
	t.Parallel()
	root := fixturesDir()
	cases := []struct {
		name    string
		options NoClientTransactionsOptions
		wantErr bool
	}{
		{"refuses an empty viewFiles list", NoClientTransactionsOptions{Root: root, ViewFiles: []string{}, MutationCallees: []string{"mutation"}}, true},
		{"refuses an empty mutationCallees list", NoClientTransactionsOptions{Root: root, ViewFiles: []string{"view/**"}, MutationCallees: []string{}}, true},
		{"accepts a non-empty pair of lists", NoClientTransactionsOptions{Root: root, ViewFiles: []string{"view/**"}, MutationCallees: []string{"mutation"}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.options.Validate(); (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, want error %v", err, tc.wantErr)
			}
		})
	}
}
