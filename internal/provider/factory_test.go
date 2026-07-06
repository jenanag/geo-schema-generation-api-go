package provider

import (
	"testing"

	"geo-schema-generation-api-go/internal/domain"
	"geo-schema-generation-api-go/internal/provider/openai"

	"github.com/stretchr/testify/require"
)

func TestNewFactoryAndGenerator(t *testing.T) {
	factory := NewFactory(nil)

	gen, err := factory.NewGenerator(" OpenAI ")

	require.NoError(t, err)
	require.IsType(t, &openai.OpenAIProvider{}, gen)
}

func TestNewGeneratorRejectsUnsupportedProvider(t *testing.T) {
	factory := NewFactory(nil)

	_, err := factory.NewGenerator("bad")

	require.Error(t, err)
	require.Equal(t, domain.CodeInvalidProvider, domain.ErrorCode(err))
}
