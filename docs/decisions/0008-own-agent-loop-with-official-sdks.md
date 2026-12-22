# 0008. Write our own agent loop on the official model SDKs

- **Status:** Accepted
- **Date:** 2026-12-21

## Context

Users should be able to choose Gemini, Claude, OpenAI or a local model. Each vendor has its own tool-calling format, and approval must stay under Podtalk's control.

## Decision

`internal/provider` defines a small `Provider` interface: send messages and tool definitions, get back text and tool calls, with streaming. One adapter per vendor uses the vendor's official Go SDK:

| Provider | Library |
| --- | --- |
| Gemini | `google.golang.org/genai` |
| Claude | `github.com/anthropics/anthropic-sdk-go` |
| OpenAI | `github.com/openai/openai-go/v3` |
| Ollama | Ollama's OpenAI-compatible API (`/v1`), through the same OpenAI SDK with a different base URL |

`internal/agent` runs the tool loop itself: call the model, decode tool calls, pass them through the safety gate and approval, return results, and stop at a final answer or after 10 tool steps. Tool JSON schemas are generated from the tools' Go input structs.

## Alternatives considered

- A Go agent framework (Genkit for Go, LangChainGo): less code to write, but approval and the safety gate must sit inside the loop, and a framework makes that harder to see and test.
- Only one provider: simpler, but the project's promise is choice, including a free local model.
- Ollama's native Go client: works, but adds a dependency on the whole Ollama module when its OpenAI-compatible API already covers tool calling.

## Consequences

About a few hundred lines of loop and adapter code that we own and test with a fake provider. Each adapter maps its vendor's tool-call format to ours. New providers implement one interface. Vendor SDK updates arrive through Dependabot; evals catch regressions.
