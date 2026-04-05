# distil-cli

`distil` is the user-facing Distil CLI. It fetches content from `proxy.distil.net` as clean Markdown, screenshots, raw payloads, and search results.

`distil-proxy` remains the daemon and machine-management CLI. This repo intentionally owns the content verbs only.

## Commands

```bash
distil fetch https://example.com
distil render https://app.example.com
distil raw https://example.com/feed.xml
distil nocache https://news.ycombinator.com
distil screenshot https://example.com -o page.png
distil search --count 5 best Go CLI patterns
```

## Configuration

Set `DISTIL_API_KEY` in your environment:

```bash
export DISTIL_API_KEY=dk_your_key
```

Optional overrides:

```bash
export DISTIL_BASE_URL=https://proxy.distil.net
```

You can also store config in `~/.distil/config.json`:

```json
{
  "api_key": "dk_your_key",
  "base_url": "https://proxy.distil.net"
}
```

## Development

```bash
make test
make build
./distil version
```

## Design

- `distil` is a thin client, not a daemon.
- The command surface is small and verb-oriented.
- Auth resolution is explicit: flags, then env, then config file.
- Output defaults to stdout so the CLI composes naturally with pipes.

