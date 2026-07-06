package api

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"geo-schema-generation-api-go/internal/domain"

	"github.com/stretchr/testify/require"
)

type mockUseCase struct {
	resp *domain.GenerateResponse
	err  error
	req  domain.GenerateRequest
}

func (m *mockUseCase) GenerateSchema(ctx context.Context, req domain.GenerateRequest) (*domain.GenerateResponse, error) {
	m.req = req
	return m.resp, m.err
}

func testRouter(t *testing.T, svc *mockUseCase) http.Handler {
	t.Helper()
	validator, err := NewRequestValidator()
	require.NoError(t, err)
	logger := slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), nil))
	handler := NewHandler(svc, validator, logger, 1<<20, true)
	return NewRouter(handler, logger)
}

func TestGenerateSchemaSuccessWithOptionalFieldsAndDebug(t *testing.T) {
	svc := &mockUseCase{resp: &domain.GenerateResponse{
		Result: domain.SchemaResult{SchemaType: "Article", SchemaMarkup: `{"@context":"https://schema.org","@type":"Article"}`},
		Debug:  &domain.DebugInfo{ProviderRequestPayload: `{"input":"[REDACTED_CONTENT]"}`, DurationMS: 7},
	}}
	router := testRouter(t, svc)
	body := `{"provider":"openai","model":"gpt-5.5","api_key":"sk","content":"Acme content","schema_type":"Article","entity":"Acme Corp","url":"https://acme.example.com/remote-teams","language":"en","debug":true}`

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/generate-schema", bytes.NewBufferString(body))
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	var got GenerateSchemaResponseDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	require.Equal(t, "Article", got.SchemaType)
	require.JSONEq(t, `{"@context":"https://schema.org","@type":"Article"}`, got.SchemaMarkup)
	require.NotNil(t, got.Debug)
	require.Equal(t, "Acme content", svc.req.Content)
	require.NotNil(t, svc.req.SchemaType)
	require.NotNil(t, svc.req.Entity)
	require.NotNil(t, svc.req.URL)
	require.NotNil(t, svc.req.Language)
}

func TestGenerateSchemaSuccessWithInferredTypeAndNoDebug(t *testing.T) {
	svc := &mockUseCase{resp: &domain.GenerateResponse{Result: domain.SchemaResult{SchemaType: "FAQPage", SchemaMarkup: `{"@context":"https://schema.org","@type":"FAQPage"}`}}}
	router := testRouter(t, svc)
	body := `{"provider":"openai","model":"gpt-5.5","api_key":"sk","content":"Question: What is Acme? Answer: A platform.","debug":false}`

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/generate-schema", bytes.NewBufferString(body))
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	var got GenerateSchemaResponseDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	require.Equal(t, "FAQPage", got.SchemaType)
	require.Nil(t, got.Debug)
	require.Nil(t, svc.req.SchemaType)
	require.Nil(t, svc.req.Entity)
	require.Nil(t, svc.req.URL)
}

func TestGenerateSchemaMalformedProviderResponseErrorDebug(t *testing.T) {
	appErr := domain.NewProviderDebugError(domain.CodeMalformedProviderResponse, "provider response could not be parsed", context.Canceled, &domain.DebugInfo{ProviderRawResponse: `{"bad":true}`, ProviderRequestPayload: `{"input":"[REDACTED_CONTENT]"}`, DurationMS: 3})
	svc := &mockUseCase{err: appErr}
	router := testRouter(t, svc)
	body := `{"provider":"openai","model":"gpt-5.5","api_key":"sk","content":"Acme content","debug":true}`

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/generate-schema", bytes.NewBufferString(body))
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadGateway, rec.Code)
	var got domain.ErrorResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	require.Equal(t, domain.CodeMalformedProviderResponse, got.Code)
	require.NotNil(t, got.Debug)
	require.Contains(t, got.Debug.ProviderRequestPayload, "[REDACTED_CONTENT]")
}

func TestGenerateSchemaMalformedProviderResponseErrorNoDebugIncludesRaw(t *testing.T) {
	appErr := domain.NewProviderDebugError(domain.CodeMalformedProviderResponse, "provider response could not be parsed", context.Canceled, &domain.DebugInfo{ProviderRawResponse: `{"bad":true}`})
	svc := &mockUseCase{err: appErr}
	router := testRouter(t, svc)
	body := `{"provider":"openai","model":"gpt-5.5","api_key":"sk","content":"Acme content","debug":false}`

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/generate-schema", bytes.NewBufferString(body))
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadGateway, rec.Code)
	var got domain.ErrorResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	require.Equal(t, `{"bad":true}`, got.ProviderRawResponse)
	require.Nil(t, got.Debug)
}

func TestGenerateSchemaValidationErrors(t *testing.T) {
	router := testRouter(t, &mockUseCase{})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/generate-schema", bytes.NewBufferString(`{"provider":"openai","model":"gpt-5.5","api_key":"sk","content":"   "}`))
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	var got domain.ValidationErrorResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	require.Equal(t, domain.CodeValidationError, got.Code)
}

func TestGenerateSchemaRejectsNonBooleanDebug(t *testing.T) {
	router := testRouter(t, &mockUseCase{})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/generate-schema", bytes.NewBufferString(`{"provider":"openai","model":"gpt-5.5","api_key":"sk","content":"content","debug":"yes"}`))
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "debug must be a boolean")
}

func TestHealthEndpoints(t *testing.T) {
	router := testRouter(t, &mockUseCase{})

	for _, path := range []string{"/live", "/ready", "/health"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
	}
}

func TestReadyNotReady(t *testing.T) {
	validator, err := NewRequestValidator()
	require.NoError(t, err)
	logger := slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), nil))
	handler := NewHandler(&mockUseCase{}, validator, logger, 1<<20, false)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	handler.Ready(rec, req)

	require.Equal(t, http.StatusServiceUnavailable, rec.Code)
}

func TestGenerateSchemaProviderUnavailableNoDebug(t *testing.T) {
	appErr := domain.NewProviderDebugError(domain.CodeProviderUnavailable, "provider request failed", context.Canceled, &domain.DebugInfo{ProviderRawResponse: `provider raw`})
	svc := &mockUseCase{err: appErr}
	router := testRouter(t, svc)
	body := `{"provider":"openai","model":"gpt-5.5","api_key":"sk","content":"Acme content"}`

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/generate-schema", bytes.NewBufferString(body))
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadGateway, rec.Code)
	require.Contains(t, rec.Body.String(), "provider raw")
}

func TestDefaultMessage(t *testing.T) {
	require.Equal(t, "validation failed", defaultMessage(domain.CodeValidationError))
	require.Equal(t, "unsupported provider", defaultMessage(domain.CodeInvalidProvider))
	require.Equal(t, "provider unavailable", defaultMessage(domain.CodeProviderUnavailable))
	require.Equal(t, "provider request timed out", defaultMessage(domain.CodeProviderTimeout))
	require.Equal(t, "provider response could not be parsed", defaultMessage(domain.CodeMalformedProviderResponse))
	require.Equal(t, "internal server error", defaultMessage("other"))
}
