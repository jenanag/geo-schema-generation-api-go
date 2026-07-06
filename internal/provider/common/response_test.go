package common

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseProviderResponseValidatesSchemaMarkupJSON(t *testing.T) {
	body := `{"schema_type":"Article","schema_markup":"{\"@context\":\"https://schema.org\",\"@type\":\"Article\"}"}`

	result, err := ParseProviderResponse(body)

	require.NoError(t, err)
	require.Equal(t, "Article", result.SchemaType)
	require.JSONEq(t, `{"@context":"https://schema.org","@type":"Article"}`, result.SchemaMarkup)
}

func TestParseProviderResponseRejectsInvalidSchemaMarkupJSON(t *testing.T) {
	body := `{"schema_type":"Article","schema_markup":"{not json}"}`

	_, err := ParseProviderResponse(body)

	require.Error(t, err)
	require.Contains(t, err.Error(), "schema_markup is not valid JSON")
}

func TestParseProviderResponseRejectsUnknownOuterFields(t *testing.T) {
	body := `{"schema_type":"Article","schema_markup":"{}","reasoning":"not allowed"}`

	_, err := ParseProviderResponse(body)

	require.Error(t, err)
}

func TestParseProviderResponseRejectsEmptyRequiredFields(t *testing.T) {
	_, err := ParseProviderResponse(`{"schema_type":"","schema_markup":"{}"}`)
	require.Error(t, err)

	_, err = ParseProviderResponse(`{"schema_type":"Article","schema_markup":""}`)
	require.Error(t, err)
}

func TestParseProviderResponseRejectsTrailingData(t *testing.T) {
	_, err := ParseProviderResponse(`{"schema_type":"Article","schema_markup":"{}"} {}`)
	require.Error(t, err)
}
