package no_domain_decisions

import "errors"

// NoDomainDecisionsOptions mirrors schema.json. Both globs lists are required.
type NoDomainDecisionsOptions struct {
	// Root is the absolute folder the globs are relative to.
	Root string `json:"root"`
	// ViewFiles are the globs of the view files the rule checks.
	ViewFiles []string `json:"viewFiles"`
	// DomainSources are the globs of the files that declare domain types.
	DomainSources []string `json:"domainSources"`
}

// Validate refuses options the rule cannot apply.
func (o NoDomainDecisionsOptions) Validate() error {
	if o.Root == "" {
		return errors.New("no-domain-decisions: root is required")
	}
	if o.ViewFiles == nil || o.DomainSources == nil {
		return errors.New("no-domain-decisions: viewFiles and domainSources are required")
	}
	return nil
}
