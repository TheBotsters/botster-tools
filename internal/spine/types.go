package spine

// Capability represents a provider the agent can access.
type Capability struct {
	Provider    string `json:"provider"`
	DisplayName string `json:"display_name"`
}

// CapabilitiesResponse is the response from POST /v1/capabilities.
type CapabilitiesResponse struct {
	Agent        string       `json:"agent"`
	Capabilities []Capability `json:"capabilities"`
}

// ProxyRequest is the request body for POST /v1/proxy/request.
type ProxyRequest struct {
	Provider string            `json:"provider"`
	Method   string            `json:"method"`
	URL      string            `json:"url"`
	Headers  map[string]string `json:"headers,omitempty"`
	Body     string            `json:"body,omitempty"`
}
