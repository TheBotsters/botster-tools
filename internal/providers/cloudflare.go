package providers

var Cloudflare = Schema{
	Name:        "cloudflare",
	DisplayName: "Cloudflare",
	BaseURL:     "https://api.cloudflare.com/client/v4",
	Actions: map[string]Action{
		"list-zones": {
			Description: "List DNS zones",
			Method:      "GET",
			Path:        "/zones",
		},
		"list-dns": {
			Description: "List DNS records for a zone",
			Method:      "GET",
			Path:        "/zones/{zone_id}/dns_records",
			Params: []Param{
				{Name: "zone_id", Position: 0, Required: true, Location: "path"},
			},
		},
	},
}
