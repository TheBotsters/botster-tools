// seklist — list capabilities available to this agent.
//
// Usage:
//
//	seklist [--json]
//	seklist --provider github
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/TheBotsters/botster-tools/internal/spine"
)

func main() {
	var jsonOutput bool
	var filterProvider string

	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--json":
			jsonOutput = true
		case "--provider":
			i++
			if i < len(args) {
				filterProvider = args[i]
			} else {
				fatal("--provider requires a value")
			}
		case "--help", "-h":
			fmt.Println("Usage: seklist [--json] [--provider <name>]")
			fmt.Println()
			fmt.Println("List capabilities available to this agent from the Botster Spine.")
			fmt.Println()
			fmt.Println("Options:")
			fmt.Println("  --json              Output as JSON")
			fmt.Println("  --provider <name>   Filter by provider name")
			os.Exit(0)
		default:
			fatal("unknown option: " + args[i])
		}
	}

	client, err := spine.NewClientFromEnv()
	if err != nil {
		fatal(err.Error())
	}

	caps, err := client.Capabilities()
	if err != nil {
		fatal(err.Error())
	}

	// Filter
	filtered := caps.Capabilities
	if filterProvider != "" {
		var f []spine.Capability
		for _, c := range filtered {
			if c.Provider == filterProvider {
				f = append(f, c)
			}
		}
		filtered = f
	}

	if jsonOutput {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(map[string]interface{}{
			"agent":        caps.Agent,
			"capabilities": filtered,
		})
		return
	}

	if len(filtered) == 0 {
		if filterProvider != "" {
			fmt.Printf("No capabilities for provider: %s\n", filterProvider)
		} else {
			fmt.Println("No capabilities available.")
		}
		return
	}

	fmt.Printf("Capabilities for agent %q:\n\n", caps.Agent)
	fmt.Printf("  %-20s %-12s %s\n", "CAPABILITY", "PROVIDER", "DESCRIPTION")
	for _, c := range filtered {
		fmt.Printf("  %-20s %-12s %s\n", c.Name, c.Provider, c.DisplayName)
	}
	fmt.Println()
}

func fatal(msg string) {
	fmt.Fprintf(os.Stderr, "seklist: %s\n", msg)
	os.Exit(1)
}
