package spine

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config holds the Spine connection details.
type Config struct {
	URL   string
	Token string
}

// LoadConfig resolves Spine config from environment or file.
//
// Resolution order:
//  1. SPINE_URL + SPINE_TOKEN env vars
//  2. SEKS_BROKER_URL + SEKS_BROKER_TOKEN env vars (compat)
//  3. ~/.openclaw/openclaw.json → seks.broker.url + seks.broker.token
func LoadConfig() (*Config, error) {
	// 1. SPINE_ env vars
	if url, token := os.Getenv("SPINE_URL"), os.Getenv("SPINE_TOKEN"); url != "" && token != "" {
		return &Config{URL: url, Token: token}, nil
	}

	// 2. SEKS_ env vars (compat)
	if url, token := os.Getenv("SEKS_BROKER_URL"), os.Getenv("SEKS_BROKER_TOKEN"); url != "" && token != "" {
		return &Config{URL: url, Token: token}, nil
	}

	// 3. openclaw.json
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("cannot determine home directory: %w", err)
	}

	configPath := filepath.Join(home, ".openclaw", "openclaw.json")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("no Spine config found. Set SPINE_URL + SPINE_TOKEN or configure %s", configPath)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("invalid JSON in %s: %w", configPath, err)
	}

	seksRaw, ok := raw["seks"]
	if !ok {
		return nil, fmt.Errorf("no 'seks' section in %s", configPath)
	}

	var seks struct {
		Broker struct {
			URL   string `json:"url"`
			Token string `json:"token"`
			Primary *struct {
				URL   string `json:"url"`
				Token string `json:"token"`
			} `json:"primary"`
		} `json:"broker"`
	}
	if err := json.Unmarshal(seksRaw, &seks); err != nil {
		return nil, fmt.Errorf("invalid seks config in %s: %w", configPath, err)
	}

	if seks.Broker.Primary != nil && seks.Broker.Primary.URL != "" && seks.Broker.Primary.Token != "" {
		return &Config{URL: seks.Broker.Primary.URL, Token: seks.Broker.Primary.Token}, nil
	}
	if seks.Broker.URL != "" && seks.Broker.Token != "" {
		return &Config{URL: seks.Broker.URL, Token: seks.Broker.Token}, nil
	}

	return nil, fmt.Errorf("no broker URL/token found in %s", configPath)
}
