package providers

// Schema defines an external service's API shape for sekdo.
type Schema struct {
	Name        string
	DisplayName string
	BaseURL     string
	Actions     map[string]Action
}

// Action defines a single API operation.
type Action struct {
	Description string
	Method      string // GET, POST, PUT, DELETE, PATCH
	Path        string // URL path template, e.g., "/user/repos" or "/repos/{owner}/{repo}"
	Params      []Param
	Body        string // "json" or "" (none)
}

// Param defines an action parameter.
type Param struct {
	Name     string
	Position int    // -1 if flag-only
	Flag     string // e.g., "--title"
	Required bool
	Location string // "path", "query", "body"
}
