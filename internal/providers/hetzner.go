package providers

var Hetzner = Schema{
	Name:        "hetzner",
	DisplayName: "Hetzner Cloud",
	BaseURL:     "https://api.hetzner.cloud/v1",
	Actions: map[string]Action{
		"list-servers": {
			Description: "List all servers",
			Method:      "GET",
			Path:        "/servers",
		},
		"get-server": {
			Description: "Get a server by ID",
			Method:      "GET",
			Path:        "/servers/{id}",
			Params: []Param{
				{Name: "id", Position: 0, Required: true, Location: "path"},
			},
		},
		"list-ssh-keys": {
			Description: "List SSH keys",
			Method:      "GET",
			Path:        "/ssh_keys",
		},
		"list-images": {
			Description: "List images",
			Method:      "GET",
			Path:        "/images",
		},
	},
}
