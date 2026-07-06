# Architecture

Stateless internal microservice for generating JSON-LD structured data markup for one piece of content. It runs after citability scoring and before publishing.

## Dependency graph

`cmd/server` wires dependencies into `internal/api`, which calls `internal/service`, which calls the domain provider interface implemented by adapter packages under `internal/provider/{name}`. Provider adapters reuse `internal/provider/common` for prompt, response schema, parsing, redacted debug payload, and raw response body capture behavior.

```text
cmd/server -> api -> service -> domain.Generator <- provider/openai
                                      ^                    |
                                      |                    v
                                  provider/common <- provider factory
config ----^
```

## Request lifecycle

1. API receives `POST /api/v1/generate-schema`.
2. Body size is capped by `MAX_REQUEST_BODY_BYTES` before JSON parsing.
3. JSON is decoded strictly and validated. Unknown fields are rejected.
4. Required string fields are checked after trimming. Optional `schema_type`, `entity`, `url`, and `language` remain nil when absent and are omitted from the provider prompt.
5. The handler passes the request to the service without logging `content` or `api_key`.
6. Service selects one provider through the factory and wraps exactly one provider call with `PROVIDER_CALL_TIMEOUT`.
7. The OpenAI adapter builds a Responses API request using shared prompt and strict outer JSON schema helpers.
8. Provider output is decoded strictly as a single outer object: `schema_type` plus `schema_markup`.
9. `schema_markup` is parsed as JSON to ensure syntactic JSON validity.
10. API serializes a single response object, not a list wrapper.

## Provider prompting

The prompt instructs the model to infer a schema.org `@type` only when `schema_type` is absent, avoid fabricated fields, and return only structured outer JSON. `schema_markup` must be a JSON string that itself contains JSON-LD.

## Validation limitation

The service validates that returned `schema_markup` is syntactically valid JSON. It does **not** perform deep validation against schema.org type/property vocabulary or semantic conformance. Adding that would require a dedicated schema.org validator dependency and is intentionally out of scope.

## Security/redaction

Provider API keys are request-scoped only. Never log or persist API keys. Never log sensitive input text. Debug provider request payloads must redact content with `[REDACTED_CONTENT]` and exclude `api_key`.

## Non-goals

- No content drafting.
- No citability scoring.
- No publishing or insertion of markup into pages.
- No calls to internal services.

## Statelessness

There is no persistence, cache, mutable global state, retry state, or in-memory cross-request state. Each request is handled independently.
