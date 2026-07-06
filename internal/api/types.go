package api

import "geo-schema-generation-api-go/internal/domain"

type GenerateSchemaRequestDTO struct {
	Provider   string  `json:"provider" validate:"required,notblank" example:"openai"`
	Model      string  `json:"model" validate:"required,notblank" example:"gpt-5.5"`
	APIKey     string  `json:"api_key" validate:"required,notblank" example:"sk-..."`
	Content    string  `json:"content" validate:"required,notblank" example:"Acme Corp offers project management software built for teams of all sizes..."`
	SchemaType *string `json:"schema_type,omitempty" validate:"omitempty,notblank" example:"Article"`
	Entity     *string `json:"entity,omitempty" validate:"omitempty,notblank" example:"Acme Corp"`
	URL        *string `json:"url,omitempty" validate:"omitempty,notblank,http_url" example:"https://acme.example.com/remote-teams"`
	Language   *string `json:"language,omitempty" validate:"omitempty,iso639_1_basic" example:"en"`
	Debug      bool    `json:"debug,omitempty" example:"false"`
}

type SchemaResultDTO struct {
	SchemaType   string `json:"schema_type" example:"Article"`
	SchemaMarkup string `json:"schema_markup" example:"{\"@context\":\"https://schema.org\",\"@type\":\"Article\"}"`
}

type GenerateSchemaResponseDTO struct {
	SchemaType   string            `json:"schema_type" example:"Article"`
	SchemaMarkup string            `json:"schema_markup" example:"{\"@context\":\"https://schema.org\",\"@type\":\"Article\"}"`
	Debug        *domain.DebugInfo `json:"debug,omitempty"`
}

func (r GenerateSchemaRequestDTO) toDomain() domain.GenerateRequest {
	return domain.GenerateRequest{
		Provider:   r.Provider,
		Model:      r.Model,
		APIKey:     r.APIKey,
		Content:    r.Content,
		SchemaType: r.SchemaType,
		Entity:     r.Entity,
		URL:        r.URL,
		Language:   r.Language,
		Debug:      r.Debug,
	}
}

func fromDomain(resp *domain.GenerateResponse, includeDebug bool) GenerateSchemaResponseDTO {
	var dto GenerateSchemaResponseDTO
	if resp != nil {
		dto.SchemaType = resp.Result.SchemaType
		dto.SchemaMarkup = resp.Result.SchemaMarkup
		if includeDebug {
			dto.Debug = resp.Debug
		}
	}
	return dto
}
