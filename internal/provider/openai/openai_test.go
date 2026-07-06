package openai

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"geo-schema-generation-api-go/internal/domain"
	"geo-schema-generation-api-go/internal/provider/common"

	"github.com/stretchr/testify/require"
)

func TestProviderRequestPayloadRedactsContentAndExcludesAPIKey(t *testing.T) {
	req := domain.GenerateRequest{APIKey: "secret-key", Model: "gpt-5.5", Content: "sensitive content"}

	payload := providerRequestPayload(req)

	require.NotContains(t, payload, "secret-key")
	require.NotContains(t, payload, "sensitive content")
	require.Contains(t, payload, common.RedactedInput)
	require.Contains(t, payload, common.ResponseSchemaName)
}

func TestProviderRequestPayloadIsValidJSON(t *testing.T) {
	payload := providerRequestPayload(domain.GenerateRequest{Model: "gpt-5.5", Content: "content"})

	var decoded map[string]any
	require.NoError(t, json.Unmarshal([]byte(payload), &decoded))
	require.Equal(t, "gpt-5.5", decoded["model"])
	require.Equal(t, false, decoded["store"])
}

func TestResponseParamsUsesStructuredJSONSchema(t *testing.T) {
	params := responseParams(domain.GenerateRequest{Model: "gpt-5.5", Content: "content"})

	require.Equal(t, "gpt-5.5", string(params.Model))
	require.NotNil(t, params.Text.Format.OfJSONSchema)
	require.Equal(t, common.ResponseSchemaName, params.Text.Format.OfJSONSchema.Name)
}

func TestNewOpenAIProviderConstructors(t *testing.T) {
	provider := NewOpenAIProvider(nil)
	require.NotNil(t, provider.httpClient)
	require.Equal(t, defaultBaseURL, provider.baseURL)

	provider = NewOpenAIProviderWithBaseURL(nil, "http://example.test/v1")
	require.Equal(t, "http://example.test/v1", provider.baseURL)
}

func TestGenerateSuccessWithMockServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/responses", r.URL.Path)
		require.Equal(t, "Bearer sk-test", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"resp_1",
			"object":"response",
			"created_at":0,
			"status":"completed",
			"model":"gpt-5.5",
			"output":[{"id":"msg_1","type":"message","status":"completed","role":"assistant","content":[{"type":"output_text","text":"{\"schema_type\":\"Article\",\"schema_markup\":\"{\\\"@context\\\":\\\"https://schema.org\\\",\\\"@type\\\":\\\"Article\\\"}\"}"}]}]
		}`))
	}))
	defer server.Close()
	provider := NewOpenAIProviderWithBaseURL(server.Client(), server.URL)

	resp, err := provider.Generate(t.Context(), domain.GenerateRequest{APIKey: "sk-test", Model: "gpt-5.5", Content: "content"})

	require.NoError(t, err)
	require.Equal(t, "Article", resp.Result.SchemaType)
	require.JSONEq(t, `{"@context":"https://schema.org","@type":"Article"}`, resp.Result.SchemaMarkup)
	require.NotNil(t, resp.Debug)
	require.Contains(t, resp.Debug.ProviderRequestPayload, common.RedactedInput)
}

func TestGenerateMapsInvalidSchemaMarkupToMalformedProviderResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"resp_1",
			"object":"response",
			"created_at":0,
			"status":"completed",
			"model":"gpt-5.5",
			"output":[{"id":"msg_1","type":"message","status":"completed","role":"assistant","content":[{"type":"output_text","text":"{\"schema_type\":\"Article\",\"schema_markup\":\"{not json}\"}"}]}]
		}`))
	}))
	defer server.Close()
	provider := NewOpenAIProviderWithBaseURL(server.Client(), server.URL)

	_, err := provider.Generate(t.Context(), domain.GenerateRequest{APIKey: "sk-test", Model: "gpt-5.5", Content: "content"})

	require.Error(t, err)
	require.Equal(t, domain.CodeMalformedProviderResponse, domain.ErrorCode(err))
}

func TestGenerateMapsHTTPErrorToProviderUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad gateway", http.StatusBadGateway)
	}))
	defer server.Close()
	provider := NewOpenAIProviderWithBaseURL(server.Client(), server.URL)

	_, err := provider.Generate(t.Context(), domain.GenerateRequest{APIKey: "sk-test", Model: "gpt-5.5", Content: "content"})

	require.Error(t, err)
	require.Equal(t, domain.CodeProviderUnavailable, domain.ErrorCode(err))
	require.Contains(t, domain.ProviderRawResponse(err), "bad gateway")
}
