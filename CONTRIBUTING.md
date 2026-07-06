# Contributing

## Scope

This service only generates JSON-LD structured data markup for content that is already ready. Do not add content drafting, citability scoring, publishing behavior, persistence, or calls to other internal services.

## Development

```powershell
go mod tidy
go test ./...
make test
make lint
make swagger
```

Use `gofmt` for all Go files. Keep generated Swagger files under `docs/` in sync after API shape changes.

## Provider changes

- Keep API keys request-scoped and excluded from logs/debug payloads.
- Treat `content` as sensitive by default and redact it as `[REDACTED_CONTENT]` in debug provider request payloads.
- Reuse `internal/provider/common` for prompt, schema, strict parsing, JSON syntax validation, and raw response capture.
- Map unusable provider output, including invalid `schema_markup` JSON, to `malformed_provider_response`.

## Validation boundary

The service checks that `schema_markup` is syntactically valid JSON. It does not validate full schema.org vocabulary conformance; do not describe returned markup as guaranteed schema.org-valid beyond JSON syntax unless a dedicated validator is added.

## Tests

Add unit tests for validation, prompt construction, parser behavior, redaction, and provider error mapping. Add handler tests for success and error paths when API contracts change. Maintain at least 80% coverage for changed packages.

