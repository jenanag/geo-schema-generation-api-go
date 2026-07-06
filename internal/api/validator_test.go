package api

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRequestValidatorValidRequest(t *testing.T) {
	validator, err := NewRequestValidator()
	require.NoError(t, err)
	schemaType := "Article"
	entity := "Acme Corp"
	url := "https://acme.example.com/remote-teams"
	language := "en"
	req := GenerateSchemaRequestDTO{Provider: "openai", Model: "gpt-5.5", APIKey: "sk", Content: "content", SchemaType: &schemaType, Entity: &entity, URL: &url, Language: &language}

	fields := validator.Validate(req)

	require.Empty(t, fields)
}

func TestRequestValidatorRejectsBlankContent(t *testing.T) {
	validator, err := NewRequestValidator()
	require.NoError(t, err)
	req := GenerateSchemaRequestDTO{Provider: "openai", Model: "gpt-5.5", APIKey: "sk", Content: "   "}

	fields := validator.Validate(req)

	require.NotEmpty(t, fields)
	require.Equal(t, "content", fields[0].Field)
}

func TestRequestValidatorRejectsBlankOptionalFields(t *testing.T) {
	validator, err := NewRequestValidator()
	require.NoError(t, err)
	schemaType := "   "
	req := GenerateSchemaRequestDTO{Provider: "openai", Model: "gpt-5.5", APIKey: "sk", Content: "content", SchemaType: &schemaType}

	fields := validator.Validate(req)

	require.NotEmpty(t, fields)
	require.Equal(t, "schema_type", fields[0].Field)
}

func TestRequestValidatorRejectsInvalidURLAndLanguage(t *testing.T) {
	validator, err := NewRequestValidator()
	require.NoError(t, err)
	url := "not-a-url"
	language := "eng"
	req := GenerateSchemaRequestDTO{Provider: "openai", Model: "gpt-5.5", APIKey: "sk", Content: "content", URL: &url, Language: &language}

	fields := validator.Validate(req)

	require.Len(t, fields, 2)
	require.ElementsMatch(t, []string{"url", "language"}, []string{fields[0].Field, fields[1].Field})
}
