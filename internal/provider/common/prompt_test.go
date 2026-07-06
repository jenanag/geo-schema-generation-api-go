package common

import (
	"testing"

	"geo-schema-generation-api-go/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestBuildUserInputOmitsOptionalFieldsWhenAbsent(t *testing.T) {
	req := domain.GenerateRequest{Content: "Acme content"}

	prompt := BuildUserInput(req)

	require.Contains(t, prompt, "Acme content")
	require.Contains(t, prompt, "infer the most appropriate")
	require.NotContains(t, prompt, "Entity/brand hint:")
	require.NotContains(t, prompt, "Canonical URL hint:")
	require.NotContains(t, prompt, "Language hint:")
}

func TestBuildUserInputIncludesOptionalFieldsWhenPresent(t *testing.T) {
	schemaType := "Article"
	entity := "Acme Corp"
	url := "https://acme.example.com/remote-teams"
	language := "en"
	req := domain.GenerateRequest{Content: "Acme content", SchemaType: &schemaType, Entity: &entity, URL: &url, Language: &language}

	prompt := BuildUserInput(req)

	require.Contains(t, prompt, "Schema type hint: Article")
	require.Contains(t, prompt, "Entity/brand hint: Acme Corp")
	require.Contains(t, prompt, "Canonical URL hint: https://acme.example.com/remote-teams")
	require.Contains(t, prompt, "Language hint: en")
}

func TestBuildRedactedUserInputExcludesContentAndAPIKey(t *testing.T) {
	req := domain.GenerateRequest{Content: "sensitive content", APIKey: "secret-key", Model: "gpt-5.5"}

	prompt := BuildRedactedUserInput(req)

	require.Contains(t, prompt, RedactedInput)
	require.NotContains(t, prompt, "sensitive content")
	require.NotContains(t, prompt, "secret-key")
}

func TestResponseSchemaIsSingleObject(t *testing.T) {
	schema := ResponseSchema()

	require.Equal(t, "object", schema["type"])
	require.Equal(t, false, schema["additionalProperties"])
	require.Contains(t, schema["required"], "schema_type")
	require.Contains(t, schema["required"], "schema_markup")
}
