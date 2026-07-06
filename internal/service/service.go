package service

import (
	"context"
	"time"

	"geo-schema-generation-api-go/internal/domain"
)

type ProviderFactory interface {
	NewGenerator(provider string) (domain.Generator, error)
}

type SchemaGenerationService struct {
	factory     ProviderFactory
	callTimeout time.Duration
}

func NewSchemaGenerationService(factory ProviderFactory, callTimeout time.Duration) *SchemaGenerationService {
	return &SchemaGenerationService{factory: factory, callTimeout: callTimeout}
}

func (s *SchemaGenerationService) GenerateSchema(ctx context.Context, req domain.GenerateRequest) (*domain.GenerateResponse, error) {
	provider, err := s.factory.NewGenerator(req.Provider)
	if err != nil {
		return nil, err
	}

	callCtx, cancel := context.WithTimeout(ctx, s.callTimeout)
	defer cancel()

	resp, err := provider.Generate(callCtx, req)
	if err != nil {
		if callCtx.Err() == context.DeadlineExceeded && domain.ErrorCode(err) != domain.CodeProviderTimeout {
			return nil, domain.NewError(domain.CodeProviderTimeout, "provider call timed out", context.DeadlineExceeded)
		}
		return nil, err
	}
	return resp, nil
}
