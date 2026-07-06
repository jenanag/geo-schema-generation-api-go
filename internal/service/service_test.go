package service

import (
	"context"
	"testing"
	"time"

	"geo-schema-generation-api-go/internal/domain"

	"github.com/stretchr/testify/require"
)

type mockFactory struct {
	generator domain.Generator
	err       error
	provider  string
}

func (m *mockFactory) NewGenerator(provider string) (domain.Generator, error) {
	m.provider = provider
	return m.generator, m.err
}

type mockGenerator struct {
	resp *domain.GenerateResponse
	err  error
	req  domain.GenerateRequest
}

func (m *mockGenerator) Generate(ctx context.Context, req domain.GenerateRequest) (*domain.GenerateResponse, error) {
	m.req = req
	return m.resp, m.err
}

func TestGenerateSchemaDelegatesToSelectedProvider(t *testing.T) {
	gen := &mockGenerator{resp: &domain.GenerateResponse{Result: domain.SchemaResult{SchemaType: "Article", SchemaMarkup: `{}`}}}
	factory := &mockFactory{generator: gen}
	svc := NewSchemaGenerationService(factory, time.Second)
	req := domain.GenerateRequest{Provider: "openai", Model: "gpt-5.5", Content: "content"}

	resp, err := svc.GenerateSchema(context.Background(), req)

	require.NoError(t, err)
	require.Equal(t, "openai", factory.provider)
	require.Equal(t, req, gen.req)
	require.Equal(t, "Article", resp.Result.SchemaType)
}

func TestGenerateSchemaReturnsFactoryError(t *testing.T) {
	factoryErr := domain.NewError(domain.CodeInvalidProvider, "unsupported provider", nil)
	svc := NewSchemaGenerationService(&mockFactory{err: factoryErr}, time.Second)

	_, err := svc.GenerateSchema(context.Background(), domain.GenerateRequest{Provider: "bad"})

	require.ErrorIs(t, err, factoryErr)
}
