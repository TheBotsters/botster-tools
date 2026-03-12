// sekgit — git operations proxied through the Botster Spine.
//
// sekgit starts a local HTTP proxy on localhost, rewrites git's HTTPS
// URLs to flow through it, and proxies every request through the Spine's
// /v1/proxy/request endpoint. The credential is injected server-side
// by the Spine. Neither sekgit nor git ever hold a credential.
//
// Usage:
//
//	sekgit <capability> clone https://github.com/org/repo.git [dest]
//	sekgit <capability> push [remote] [branch]
//	sekgit <capability> pull [remote] [branch]
package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"github.com/TheBotsters/botster-tools/internal/spine"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		usage()
	}

	capabilityName := args[0]
	gitArgs := args[1:]

	if len(gitArgs) == 0 {
		fmt.Fprintf(os.Stderr, "sekgit: missing git command\n")
		usage()
	}

	client, err := spine.NewClientFromEnv()
	if err != nil {
		fatal(err.Error())
	}

	// Start local proxy server
	proxy := &gitProxy{
		spine:      client,
		capability: capabilityName,
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fatal("failed to start local proxy: " + err.Error())
	}
	defer listener.Close()

	port := listener.Addr().(*net.TCPAddr).Port
	localBase := fmt.Sprintf("http://127.0.0.1:%d", port)

	go http.Serve(listener, proxy)

	// Rewrite git args: replace https://github.com URLs with local proxy URLs
	// git -c url.<local>/github/.insteadOf=https://github.com/ <args...>
	fullGitArgs := []string{
		"-c", fmt.Sprintf("url.%s/github/.insteadOf=https://github.com/", localBase),
		"-c", "credential.helper=",  // disable credential helpers
	}
	fullGitArgs = append(fullGitArgs, gitArgs...)

	env := append(os.Environ(), "GIT_TERMINAL_PROMPT=0")

	cmd := exec.Command("git", fullGitArgs...)
	cmd.Env = env
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		fatal(err.Error())
	}
}

// gitProxy is an HTTP server that handles git smart HTTP protocol requests
// and proxies them through the Spine.
type gitProxy struct {
	spine      *spine.Client
	capability string
}

func (p *gitProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// URL comes in as /github/org/repo.git/info/refs etc.
	// We need to map back to the real HTTPS URL.
	path := r.URL.Path

	var targetURL string
	if strings.HasPrefix(path, "/github/") {
		targetURL = "https://github.com/" + strings.TrimPrefix(path, "/github/")
	} else {
		http.Error(w, "unknown provider path: "+path, http.StatusBadGateway)
		return
	}

	// Append query string
	if r.URL.RawQuery != "" {
		targetURL += "?" + r.URL.RawQuery
	}

	// Read request body
	var bodyStr string
	if r.Body != nil {
		body, _ := io.ReadAll(r.Body)
		if len(body) > 0 {
			bodyStr = string(body)
		}
	}

	// Forward relevant headers
	headers := map[string]string{}
	for _, k := range []string{"Content-Type", "Accept", "Git-Protocol"} {
		if v := r.Header.Get(k); v != "" {
			headers[k] = v
		}
	}
	// Add User-Agent for GitHub
	headers["User-Agent"] = "sekgit/1.0"

	proxyReq := &spine.ProxyRequest{
		Capability: p.capability,
		Method:     r.Method,
		URL:        targetURL,
		Headers:    headers,
		Body:       bodyStr,
	}

	resp, err := p.spine.Proxy(proxyReq)
	if err != nil {
		http.Error(w, "spine proxy error: "+err.Error(), http.StatusBadGateway)
		return
	}

	// Forward response headers
	for k, vv := range resp.Headers {
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	w.Write(resp.Body)
}

func usage() {
	fmt.Println(`Usage: sekgit <capability> <git-command> [args...]

Git operations proxied through the Botster Spine. Credentials are
injected server-side — neither sekgit nor git ever hold a secret.

The first argument is the capability name (e.g., "github-botsters").
All subsequent arguments are passed to git.

Examples:
  sekgit github-botsters clone https://github.com/org/repo.git
  sekgit github-botsters push origin main
  sekgit github-botsters pull`)
	os.Exit(1)
}

func fatal(msg string) {
	fmt.Fprintf(os.Stderr, "sekgit: %s\n", msg)
	os.Exit(1)
}
