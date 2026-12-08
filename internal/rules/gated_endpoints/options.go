package gated_endpoints

import "errors"

// GatedEndpointsOptions mirrors schema.json. All three fields are required.
type GatedEndpointsOptions struct {
	// Root is the absolute folder the globs are relative to.
	Root string `json:"root"`
	// BackendFiles are the globs of the backend files the rule checks.
	BackendFiles []string `json:"backendFiles"`
	// AllowedBuilders are the names an exported endpoint's call chain may start from.
	AllowedBuilders []string `json:"allowedBuilders"`
	// IgnoreCallees are other names a call chain may start from (schema helpers, validators).
	IgnoreCallees []string `json:"ignoreCallees"`
}

// Validate refuses options the rule cannot apply.
func (o GatedEndpointsOptions) Validate() error {
	if o.Root == "" {
		return errors.New("gated-endpoints: root is required")
	}
	if o.BackendFiles == nil || o.AllowedBuilders == nil || o.IgnoreCallees == nil {
		return errors.New("gated-endpoints: backendFiles, allowedBuilders and ignoreCallees are required")
	}
	return nil
}
