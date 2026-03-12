package spine

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client talks to the Botster Spine API.
type Client struct {
	url    string
	token  string
	http   *http.Client
}

// NewClient creates a Spine client from config.
func NewClient(cfg *Config) *Client {
	return &Client{
		url:   strings.TrimRight(cfg.URL, "/"),
		token: cfg.Token,
		http:  &http.Client{Timeout: 30 * time.Second},
	}
}

// NewClientFromEnv loads config and creates a client.
func NewClientFromEnv() (*Client, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, err
	}
	return NewClient(cfg), nil
}

// Capabilities returns the list of providers this agent can access.
func (c *Client) Capabilities() (*CapabilitiesResponse, error) {
	resp, err := c.post("/v1/capabilities", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, c.apiError(resp)
	}

	var result CapabilitiesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode capabilities response: %w", err)
	}
	return &result, nil
}

// ProxyResponse holds the result of a proxied HTTP request.
type ProxyResponse struct {
	StatusCode int
	Headers    http.Header
	Body       []byte
}

// Proxy sends an HTTP request through the Spine's proxy engine.
func (c *Client) Proxy(req *ProxyRequest) (*ProxyResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal proxy request: %w", err)
	}

	resp, err := c.post("/v1/proxy/request", body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read proxy response: %w", err)
	}

	return &ProxyResponse{
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		Body:       respBody,
	}, nil
}

func (c *Client) post(path string, body []byte) (*http.Response, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}

	req, err := http.NewRequest("POST", c.url+path, reader)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	return c.http.Do(req)
}

func (c *Client) apiError(resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)

	// Try to extract error message from JSON
	var errResp struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(body, &errResp) == nil && errResp.Error != "" {
		return fmt.Errorf("spine %d: %s", resp.StatusCode, errResp.Error)
	}

	if len(body) > 0 {
		return fmt.Errorf("spine %d: %s", resp.StatusCode, string(body))
	}
	return fmt.Errorf("spine %d", resp.StatusCode)
}
