package spine

// Capability represents a capability granted to the agent.
type Capability struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Provider    string `json:"provider"`
}

// CapabilitiesResponse is the response from POST /v1/capabilities.
type CapabilitiesResponse struct {
	Agent        string       `json:"agent"`
	Capabilities []Capability `json:"capabilities"`
}

// ProxyRequest is the request body for POST /v1/proxy/request.
type ProxyRequest struct {
	Capability string            `json:"capability"`
	Method     string            `json:"method"`
	URL        string            `json:"url"`
	Headers    map[string]string `json:"headers,omitempty"`
	Body       string            `json:"body,omitempty"`
}
