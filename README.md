# botster-tools

CLI tools for AI agents to interact with external services through the [Botster Spine](https://github.com/TheBotsters/botster-broker-go). Agents never see secrets — the Spine injects credentials server-side.

## Tools

### seklist

List capabilities available to this agent.

```bash
$ seklist
Capabilities for agent "nira":

  cloudflare      Cloudflare
  github          GitHub
  hetzner         Hetzner Cloud

$ seklist --json
```

### sekdo

Capability-first CLI. The agent says *what it wants*, the Spine handles authentication.

```bash
# Discovery
$ sekdo providers
$ sekdo github actions
$ sekdo github list-repos --help

# Execute
$ sekdo github list-repos
$ sekdo github list-issues TheBotsters/book
$ sekdo hetzner list-servers
$ sekdo cloudflare list-zones

# Flags
$ sekdo github list-repos --json
$ sekdo github list-repos --verbose
$ sekdo github list-repos --dry-run
```

### sekgit

Git operations proxied through the Spine. Neither sekgit nor git ever hold a credential.

```bash
$ sekgit clone https://github.com/TheBotsters/book.git
$ sekgit push origin main
$ sekgit pull
```

sekgit starts a local HTTP proxy, rewrites git URLs to flow through it, and proxies every request through the Spine's credential injection engine.

## Configuration

Tools resolve Spine connection in order:

1. **`SPINE_URL`** + **`SPINE_TOKEN`** environment variables
2. **`SEKS_BROKER_URL`** + **`SEKS_BROKER_TOKEN`** (compat)
3. **`~/.openclaw/openclaw.json`** → `seks.broker.url` + `seks.broker.token`

## Build

```bash
make build           # builds to ./bin/
make install         # installs to ~/.local/bin/
make build-linux-amd64   # cross-compile for Linux
make build-darwin-arm64  # cross-compile for macOS
```

Requires Go 1.21+.

## Architecture

See [Botster Spine Architecture](https://github.com/TheBotsters/botster-broker-go/blob/demo/docs/architecture.md) for the full design — why agents never see secrets, how the proxy engine works, and how these tools fit in.

## License

MIT
