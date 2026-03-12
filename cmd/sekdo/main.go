// sekdo — capability-first CLI for agents to interact with external services.
//
// Usage:
//
//	sekdo capabilities
//	sekdo <capability> actions
//	sekdo <capability> <action> [args...] [--flags]
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/TheBotsters/botster-tools/internal/providers"
	"github.com/TheBotsters/botster-tools/internal/spine"
)

func main() {
	args := os.Args[1:]

	// Extract global flags
	var jsonOutput, verbose, dryRun bool
	var remaining []string
	for _, arg := range args {
		switch arg {
		case "--json":
			jsonOutput = true
		case "--verbose":
			verbose = true
		case "--dry-run":
			dryRun = true
		case "--help", "-h":
			usage()
		default:
			remaining = append(remaining, arg)
		}
	}

	if len(remaining) == 0 {
		usage()
	}

	command := remaining[0]

	// "providers" — list all known provider schemas (local, no network)
	if command == "providers" {
		all := providers.All()
		sort.Slice(all, func(i, j int) bool { return all[i].Name < all[j].Name })
		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			enc.Encode(all)
			return
		}
		fmt.Println("PROVIDER       DESCRIPTION")
		for _, p := range all {
			fmt.Printf("%-15s%s\n", p.Name, p.DisplayName)
		}
		return
	}

	// "capabilities" — list granted capabilities from Spine
	if command == "capabilities" {
		client, err := spine.NewClientFromEnv()
		if err != nil {
			fatal(err.Error())
		}
		caps, err := client.Capabilities()
		if err != nil {
			fatal(err.Error())
		}
		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			enc.Encode(caps)
			return
		}
		if len(caps.Capabilities) == 0 {
			fmt.Println("No capabilities granted.")
			return
		}
		fmt.Printf("Capabilities for agent %q:\n\n", caps.Agent)
		fmt.Printf("  %-20s %-12s %s\n", "CAPABILITY", "PROVIDER", "DESCRIPTION")
		for _, c := range caps.Capabilities {
			fmt.Printf("  %-20s %-12s %s\n", c.Name, c.Provider, c.DisplayName)
		}
		fmt.Println()
		return
	}

	// First arg is a capability name. Resolve it to a provider.
	capabilityName := command

	client, err := spine.NewClientFromEnv()
	if err != nil {
		fatal(err.Error())
	}

	caps, err := client.Capabilities()
	if err != nil {
		fatal(err.Error())
	}

	var cap *spine.Capability
	for i := range caps.Capabilities {
		if caps.Capabilities[i].Name == capabilityName {
			cap = &caps.Capabilities[i]
			break
		}
	}
	if cap == nil {
		fmt.Fprintf(os.Stderr, "sekdo: capability %q not found\n", capabilityName)
		fmt.Fprintf(os.Stderr, "\nAvailable capabilities:\n")
		for _, c := range caps.Capabilities {
			fmt.Fprintf(os.Stderr, "  %-20s %s\n", c.Name, c.DisplayName)
		}
		os.Exit(1)
	}

	// Look up provider schema
	schema := providers.Get(cap.Provider)
	if schema == nil {
		fatal(fmt.Sprintf("no local schema for provider %q (capability %q)\n"+
			"Run 'sekdo providers' to see known provider schemas.", cap.Provider, capabilityName))
	}

	// "<capability> actions" or no action
	if len(remaining) < 2 || remaining[1] == "actions" {
		names := make([]string, 0, len(schema.Actions))
		for name := range schema.Actions {
			names = append(names, name)
		}
		sort.Strings(names)

		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			enc.Encode(schema.Actions)
			return
		}
		fmt.Printf("Actions for %s (capability %q):\n\n", schema.DisplayName, capabilityName)
		fmt.Println("ACTION           DESCRIPTION")
		for _, name := range names {
			fmt.Printf("%-17s%s\n", name, schema.Actions[name].Description)
		}
		return
	}

	actionName := remaining[1]
	action, ok := schema.Actions[actionName]
	if !ok {
		fatal(fmt.Sprintf("unknown action: %s for provider %s\nRun 'sekdo %s actions' to see available actions.",
			actionName, schema.Name, capabilityName))
	}

	// "--help" on action
	if len(remaining) > 2 && remaining[2] == "--help" {
		fmt.Printf("%s %s — %s\n\n", capabilityName, actionName, action.Description)
		fmt.Printf("Method: %s\nPath:   %s\n", action.Method, action.Path)
		if len(action.Params) > 0 {
			fmt.Println("\nParameters:")
			for _, p := range action.Params {
				req := "optional"
				if p.Required {
					req = "required"
				}
				label := p.Name
				if p.Flag != "" {
					label = p.Flag
				}
				fmt.Printf("  %-15s %-10s [%s]\n", label, req, p.Location)
			}
		}
		return
	}

	// Parse action args
	actionArgs := remaining[2:]
	positionalArgs, flags := splitArgs(actionArgs)

	// Handle "owner/repo" shorthand for github
	if schema.Name == "github" && len(positionalArgs) >= 1 && strings.Contains(positionalArgs[0], "/") {
		parts := strings.SplitN(positionalArgs[0], "/", 2)
		positionalArgs = append([]string{parts[0], parts[1]}, positionalArgs[1:]...)
	}

	// Resolve params
	pathParams := map[string]string{}
	queryParams := map[string]string{}
	bodyParams := map[string]string{}

	for _, p := range action.Params {
		var val string
		if p.Position >= 0 && p.Position < len(positionalArgs) {
			val = positionalArgs[p.Position]
		}
		if p.Flag != "" {
			flagName := strings.TrimPrefix(p.Flag, "--")
			if v, ok := flags[flagName]; ok {
				val = v
			}
		}
		if val == "" && p.Required {
			label := p.Name
			if p.Flag != "" {
				label = p.Flag
			}
			fatal(fmt.Sprintf("missing required parameter: %s", label))
		}
		if val == "" {
			continue
		}
		switch p.Location {
		case "path":
			pathParams[p.Name] = val
		case "query":
			queryParams[p.Name] = val
		case "body":
			bodyParams[p.Name] = val
		}
	}

	// Build URL
	path := action.Path
	for k, v := range pathParams {
		path = strings.ReplaceAll(path, "{"+k+"}", v)
	}
	url := schema.BaseURL + path

	// Build query string
	if len(queryParams) > 0 {
		parts := make([]string, 0, len(queryParams))
		for k, v := range queryParams {
			parts = append(parts, k+"="+v)
		}
		url += "?" + strings.Join(parts, "&")
	}

	// Build body
	var bodyStr string
	if action.Body == "json" && len(bodyParams) > 0 {
		b, _ := json.Marshal(bodyParams)
		bodyStr = string(b)
	}

	headers := map[string]string{
		"Accept": "application/json",
	}
	if bodyStr != "" {
		headers["Content-Type"] = "application/json"
	}

	proxyReq := &spine.ProxyRequest{
		Capability: capabilityName,
		Method:     action.Method,
		URL:        url,
		Headers:    headers,
		Body:       bodyStr,
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "→ %s %s (capability: %s, provider: %s)\n", action.Method, url, capabilityName, cap.Provider)
		if bodyStr != "" {
			fmt.Fprintf(os.Stderr, "→ Body: %s\n", bodyStr)
		}
	}

	if dryRun {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(proxyReq)
		return
	}

	// Execute via Spine
	resp, err := client.Proxy(proxyReq)
	if err != nil {
		fatal(err.Error())
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "← %d\n", resp.StatusCode)
	}

	if resp.StatusCode >= 400 {
		fmt.Fprintf(os.Stderr, "sekdo: %s %s returned %d\n", action.Method, url, resp.StatusCode)
		os.Stderr.Write(resp.Body)
		fmt.Fprintln(os.Stderr)
		os.Exit(1)
	}

	// Output
	if jsonOutput {
		// Pretty-print if it's JSON
		var raw json.RawMessage
		if json.Unmarshal(resp.Body, &raw) == nil {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			enc.Encode(raw)
			return
		}
	}
	os.Stdout.Write(resp.Body)
	fmt.Println()
}

func splitArgs(args []string) (positional []string, flags map[string]string) {
	flags = make(map[string]string)
	for i := 0; i < len(args); i++ {
		if strings.HasPrefix(args[i], "--") {
			key := strings.TrimPrefix(args[i], "--")
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "--") {
				flags[key] = args[i+1]
				i++
			} else {
				flags[key] = ""
			}
		} else {
			positional = append(positional, args[i])
		}
	}
	return
}

func usage() {
	fmt.Println(`Usage: sekdo <capability> <action> [args...] [flags]

Discovery:
  sekdo capabilities             List granted capabilities (from Spine)
  sekdo providers                List known provider schemas (local)
  sekdo <capability> actions     List actions for a capability
  sekdo <capability> <action> --help  Show action details

Examples:
  sekdo github-botsters list-repos
  sekdo github-botsters get-repo TheBotsters/book
  sekdo hetzner list-servers

Global flags:
  --json       JSON output
  --verbose    Show request details on stderr
  --dry-run    Show what would happen without executing`)
	os.Exit(0)
}

func fatal(msg string) {
	fmt.Fprintf(os.Stderr, "sekdo: %s\n", msg)
	os.Exit(1)
}
