# GEO Schema Markup Generation API

Stateless internal microservice for generating JSON-LD structured data markup for a piece of content. It runs after citability scoring and before publishing.

## Responsibility

- Generates one JSON-LD markup artifact for one piece of ready content.
- Does not draft content, score citability, publish content, or call other internal services.
- Validates returned `schema_markup` as syntactically valid JSON before returning success.
- Does not perform full schema.org vocabulary conformance validation.

## Architecture

- `cmd/server`: wiring, HTTP server, dependency injection.
- `internal/api`: HTTP handlers, validation, JSON serialization, Swagger annotations.
- `internal/service`: use case and provider invocation timeout.
- `internal/provider`: provider factory.
- `internal/provider/common`: shared prompt, strict response schema, parsing, JSON syntax check, redacted debug payload, and raw response capture helpers.
- `internal/provider/openai`: OpenAI transport/auth adapter using the official SDK and Responses API.
- `internal/domain`: models, interfaces, typed errors.
- `internal/config`: environment configuration.

## API

- `POST /api/v1/generate-schema`
- `GET /live` → `{"status":"ok"}`
- `GET /ready` → `{"status":"ready"}` when configured and wired
- `GET /health` → `{"status":"healthy"}`
- `GET /swagger/index.html`

Example response:

```json
{
  "schema_type": "Article",
  "schema_markup": "{\"@context\":\"https://schema.org\",\"@type\":\"Article\"}"
}
```

## Run locally

```powershell
go mod download
go run ./cmd/server
```

## Test, lint, build

```powershell
make fmt
make test
make lint
make build
```

## Swagger

```powershell
make swagger
```

Swagger UI is available at `/swagger/index.html` when the server runs.

## Docker

```powershell
docker compose up --build
```

## Adding a provider

Add a new adapter under `internal/provider/{name}` that implements `domain.Generator`, then add it to `Factory.NewGenerator`. Reuse `internal/provider/common` for shared prompt/schema/parser/raw-capture behavior where possible. Keep API keys request-scoped only and out of logs/debug payloads.
