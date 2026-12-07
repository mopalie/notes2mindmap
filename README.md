# notes2mindmap

A lightweight, zero-dependency Go CLI & library that turns Markdown or unstructured team notes into structured **Mind Map JSON** and **Mermaid `mindmap`** diagrams—with built-in support for **xAI Grok API** (and any OpenAI-compatible endpoint).

Built as an open-source companion utility inspired by the knowledge-organization and mind-mapping workflow in [Team Brain](https://team.haohuoban.com).

## Features

- **Zero external Go dependencies** (`go 1.22+` standard library only).
- **Offline deterministic mode (default)**: Parses Markdown headings, nested bullet/numbered lists, and paragraphs into a stable tree with deterministic IDs (`n0`, `n0-1`, ...).
- **xAI Grok / OpenAI-compatible LLM mode (`-llm`)**: Synthesizes messy, unstructured notes into a clean hierarchical mind map via `https://api.x.ai/v1/chat/completions` (configurable `-base-url` and `-model`).
- **Two output formats**:
  - `-format mermaid`: Ready-to-render Mermaid `mindmap` diagram with safe escaping.
  - `-format json`: Canonical indented JSON tree for web/canvas renderers.

## Quick Start

### Run tests

```bash
go test -v ./...
```

### Offline mode (no API key required)

```bash
go run ./cmd/notes2mindmap -in examples/team-notes.md -format mermaid
```

Example output:

```mermaid
mindmap
  root((Team Knowledge Sync))
    "Information Capture"
      "Collect scattered meeting notes and links"
        "Keep strict workspace permission boundaries"
        "Normalize tags and timestamps"
      "Link notes to structured object profiles"
    "Mind Map Generation"
      "Build clean topic hierarchies from raw records"
      "Support human editing after AI synthesis"
      "Export to Mermaid and canonical JSON"
```

Export canonical JSON instead:

```bash
go run ./cmd/notes2mindmap -in examples/team-notes.md -format json
```

### LLM mode with xAI Grok API

```bash
export XAI_API_KEY="your-xai-api-key"
go run ./cmd/notes2mindmap -llm -in examples/team-notes.md -model grok-3-mini -format mermaid
```

You can also pipe text via stdin and override `-base-url` for any OpenAI-compatible provider:

```bash
cat raw-notes.txt | go run ./cmd/notes2mindmap -llm -title "Project Brainstorm" -format json
```

## License

MIT License. See [LICENSE](LICENSE).
