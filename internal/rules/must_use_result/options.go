package must_use_result

// MustUseResultOptions mirrors schema.json.
type MustUseResultOptions struct {
	// Consumers maps a file (matched by the end of its path) to the functions
	// declared there that consume a Result.
	Consumers map[string][]string `json:"consumers,omitempty"`

	// ResolverFile names the one file whose Promise resolvers may take a Result.
	ResolverFile string `json:"resolverFile,omitempty"`
}
