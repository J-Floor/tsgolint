package no_client_transactions

import "errors"

// NoClientTransactionsOptions mirrors schema.json. Both lists must be non-empty.
type NoClientTransactionsOptions struct {
	// Root is the absolute folder the globs are relative to.
	Root string `json:"root"`
	// ViewFiles are the globs of the view files the rule checks.
	ViewFiles []string `json:"viewFiles"`
	// MutationCallees are the names of the calls that write.
	MutationCallees []string `json:"mutationCallees"`
}

// Validate refuses options the rule cannot apply.
func (o NoClientTransactionsOptions) Validate() error {
	if o.Root == "" {
		return errors.New("no-client-transactions: root is required")
	}
	if len(o.ViewFiles) == 0 {
		return errors.New("no-client-transactions: viewFiles needs at least one glob")
	}
	if len(o.MutationCallees) == 0 {
		return errors.New("no-client-transactions: mutationCallees needs at least one name")
	}
	return nil
}
