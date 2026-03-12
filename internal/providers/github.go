package providers

var GitHub = Schema{
	Name:        "github",
	DisplayName: "GitHub",
	BaseURL:     "https://api.github.com",
	Actions: map[string]Action{
		"list-repos": {
			Description: "List repositories for authenticated user",
			Method:      "GET",
			Path:        "/user/repos",
		},
		"list-org-repos": {
			Description: "List repositories for an organization",
			Method:      "GET",
			Path:        "/orgs/{org}/repos",
			Params: []Param{
				{Name: "org", Position: 0, Required: true, Location: "path"},
			},
		},
		"get-repo": {
			Description: "Get a repository",
			Method:      "GET",
			Path:        "/repos/{owner}/{repo}",
			Params: []Param{
				{Name: "owner", Position: 0, Required: true, Location: "path"},
				{Name: "repo", Position: 1, Required: true, Location: "path"},
			},
		},
		"list-issues": {
			Description: "List issues for a repository",
			Method:      "GET",
			Path:        "/repos/{owner}/{repo}/issues",
			Params: []Param{
				{Name: "owner", Position: 0, Required: true, Location: "path"},
				{Name: "repo", Position: 1, Required: true, Location: "path"},
			},
		},
		"create-issue": {
			Description: "Create an issue",
			Method:      "POST",
			Path:        "/repos/{owner}/{repo}/issues",
			Params: []Param{
				{Name: "owner", Position: 0, Required: true, Location: "path"},
				{Name: "repo", Position: 1, Required: true, Location: "path"},
				{Name: "title", Flag: "--title", Required: true, Location: "body"},
				{Name: "body", Flag: "--body", Required: false, Location: "body"},
			},
			Body: "json",
		},
		"list-prs": {
			Description: "List pull requests for a repository",
			Method:      "GET",
			Path:        "/repos/{owner}/{repo}/pulls",
			Params: []Param{
				{Name: "owner", Position: 0, Required: true, Location: "path"},
				{Name: "repo", Position: 1, Required: true, Location: "path"},
			},
		},
	},
}
