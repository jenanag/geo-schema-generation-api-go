# API

## POST `/api/v1/generate-schema`

Generate valid JSON-LD structured data markup for one piece of already-ready content.

Request:

```json
{
  "provider": "openai",
  "model": "gpt-5.5",
  "api_key": "...",
  "content": "Acme Corp offers project management software built for teams of all sizes...",
  "schema_type": "Article",
  "entity": "Acme Corp",
  "url": "https://acme.example.com/remote-teams",
  "language": "en",
  "debug": false
}
```

Required fields: `provider`, `model`, `api_key`, `content`.

Optional fields:

- `schema_type`: non-empty schema.org `@type` hint when present. No enum is enforced.
- `entity`: non-empty brand/organization hint when present.
- `url`: syntactically plausible `http` or `https` URL when present.
- `language`: ISO 639-1 two-letter language hint when present.
- `debug`: boolean.

Response:

```json
{
  "schema_type": "Article",
  "schema_markup": "{\"@context\":\"https://schema.org\",\"@type\":\"Article\",\"headline\":\"...\",\"author\":{\"@type\":\"Organization\",\"name\":\"Acme Corp\"}}"
}
```

`schema_markup` is a string containing JSON-LD. The service parses it as JSON before returning success. If parsing fails, the request fails with `malformed_provider_response`.

Debug success response includes redacted provider request payload and raw provider response:

```json
{
  "schema_type": "Article",
  "schema_markup": "{\"@context\":\"https://schema.org\",\"@type\":\"Article\"}",
  "debug": {
    "provider_raw_response": "...",
    "provider_request_payload": "{... [REDACTED_CONTENT], no api_key ...}",
    "duration_ms": 842
  }
}
```

`api_key` is request-scoped only and is never logged, cached, persisted, or returned. `content` is sensitive by default and is not logged; debug provider payloads use `[REDACTED_CONTENT]`.

## Health

```json
GET /live   -> 200 {"status":"ok"}
GET /ready  -> 200 {"status":"ready"}
GET /health -> 200 {"status":"healthy"}
```

If not ready:

```json
{"code":"internal_error","message":"service not ready"}
```

## Errors

Provider failures use `provider_unavailable`, provider timeouts use `provider_timeout`, malformed provider output or invalid returned `schema_markup` JSON uses `malformed_provider_response`, unsupported provider names use `invalid_provider`, and request validation failures use `validation_error`.
