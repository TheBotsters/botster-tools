package providers

import "strings"

var registry = map[string]*Schema{}

func init() {
	register(&GitHub)
	register(&Hetzner)
	register(&Cloudflare)
}

func register(s *Schema) {
	registry[s.Name] = s
}

// Get returns a provider schema by name, or nil.
func Get(name string) *Schema {
	return registry[strings.ToLower(name)]
}

// All returns all registered provider schemas.
func All() []*Schema {
	out := make([]*Schema, 0, len(registry))
	for _, s := range registry {
		out = append(out, s)
	}
	return out
}
