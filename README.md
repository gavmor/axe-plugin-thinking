# Axe Hide-Thinking Plugin

A WASM plugin for the Axe microkernel that strips inline thinking/reasoning tokens from LLM output before they reach your pipeline.

## Problem

Many LLMs emit "thinking" tokens alongside their actual response. These tokens are model-specific and break downstream consumers that expect clean output:

| Model | Thinking Format |
|-------|----------------|
| Qwen 3.x | `<think>reasoning here...</think>` |
| Gemma 4 | `<\|channel>thought reasoning here...<channel\|>` |
| DeepSeek R1 | `<think>reasoning here...</think>` |

When axe pipes LLM output into a structured pipeline (e.g., JSON parsing), these prefixed thinking tokens cause parse failures:

```
JSON Parse error: Unterminated string at step:outline
```

The `/no_think` system prompt directive only works for Qwen. Gemma 4 ignores it entirely.

## Solution

This plugin provides two complementary mechanisms:

### 1. Kernel-Side Filtering (Plugin Presence)

When `hide_thinking.wasm` is loaded into the axe plugins directory, the kernel detects `hide_thinking` in the tool registry and automatically strips inline thinking tokens from all LLM output — both streaming and non-streaming paths.

**Streaming:** A stateful chunk filter tracks thinking block boundaries across SSE chunks, suppressing output between open/close tags in real time.

**Non-streaming:** A regex pass strips complete thinking blocks from the final response content before it is returned to the caller.

### 2. Ollama `think` Parameter (Provider-Level)

For Ollama-hosted models, axe now supports a top-level `think` parameter in the agent TOML. This tells the model itself whether to emit thinking tokens, rather than stripping them after the fact:

```toml
[params]
think = false
```

This maps to the `"think"` field in the Ollama Chat API request body (a top-level field, not inside `options`). When set to `false`, models that support it (Qwen, DeepSeek) will suppress thinking at the source. For models that ignore this field (Gemma 4), the kernel-side filter provides the fallback.

## Architecture

```
LLM Response
    │
    ├── Ollama: think=false suppresses at source (if model supports it)
    │
    ▼
Axe Kernel (DrainEventStream / Send)
    │
    ├── registry.Has("hide_thinking") ? → filterThinkingChunk() strips inline tags
    │
    ▼
Clean output → Pipeline / User
```

The plugin itself follows the standard WASM Reactor pattern. Its `Execute` handler receives `EventDTO` payloads with `Type: "thinking"` and returns an empty `ToolResult`, signaling suppression. This prepares the plugin for future event-dispatch integration where the kernel routes thinking blocks through plugins for richer handling (e.g., logging thinking to a file while hiding from stdout).

## Prerequisites

- Go 1.26+
- Axe microkernel with `hide_thinking` registry detection (kernel changes in `pkg/kernel/thinking.go`)

## Compilation

```bash
GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o thinking.wasm ./cmd/thinking
```

## Installation

Drop the compiled binary into your axe plugins directory:

```bash
cp thinking.wasm ~/.local/share/axe/plugins/
```

Then run axe with `--plugins-dir`:

```bash
axe run my-agent --plugins-dir ~/.local/share/axe/plugins/
```

## Local Development

For local development across the axeverse monorepo, use a `go.work` file at the workspace root:

```go
go 1.26.1

use (
    ./axe
    ./axe-plugin-thinking
)

replace (
    github.com/gavmor/axe-protocol v0.1.0 => ./axe-protocol
    github.com/gavmor/wasm-microkernel v0.1.0 => ./wasm-microkernel
)
```

This keeps each module's `go.mod` clean (no `replace` directives) while allowing local cross-module development. CI fetches dependencies directly from GitHub using `GOPRIVATE`.

## Testing

```bash
go test -v -count=1 ./...
```

Runs three tests:

- **ABIConformance** — validates WASM exports (`Metadata`, `Execute`, `allocate`)
- **Metadata** — verifies tool name is `hide_thinking` with a non-empty description
- **Execute_HidesThinking** — sends a `thinking` event, confirms empty content returned

## Distribution (OCI)

```bash
oras push ghcr.io/jrswab/axe-plugin-thinking:v0.1.0 \
  thinking.wasm:application/vnd.module.wasm.content.layer.v1+wasm
```

## Axe Host Changes

This plugin requires the following minimal additions to the axe host (in `pkg/kernel/`):

| File | Change |
|------|--------|
| `kernel.go` | `HideThinking` field; set from `registry.Has("hide_thinking")` after plugin load |
| `thinking.go` | `StripThinkingTokens()` (regex) and `filterThinkingChunk()` (streaming state machine) |
| `thinking_test.go` | 13 unit tests covering both filter functions |

And the Ollama `think` parameter:

| File | Change |
|------|--------|
| `internal/agent/agent.go` | `Think *bool` in `ParamsConfig` |
| `pkg/protocol/protocol.go` | `Think *bool` in `Request` |
| `internal/provider/ollama.go` | `Think *bool` in `ollamaRequest`, wired in `Send()` and `SendStream()` |
| `cmd/run.go` | Passes `cfg.Params.Think` to provider request |
