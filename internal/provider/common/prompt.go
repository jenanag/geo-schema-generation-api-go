package common

import (
	"strings"

	"geo-schema-generation-api-go/internal/domain"
)

const (
	ResponseSchemaName = "schema_generation_response"
	RedactedInput      = "[REDACTED_CONTENT]"
)

func SystemInstructions() string {
	return strings.Join([]string{
		"You are a structured-output service that generates JSON-LD structured data markup for already-approved content.",
		"Return only JSON matching the provided outer schema and no text outside the JSON response.",
		"The outer response has schema_type and schema_markup string fields. schema_markup must itself be a string containing syntactically valid JSON-LD.",
		"If schema_type is not provided, choose the most appropriate schema.org @type based only on the content's actual structure and purpose.",
		"Populate only fields grounded in the provided content, entity, url, or language hints. Do not fabricate dates, authors, publishers, ratings, prices, or other unsupported values.",
		"Omit optional schema.org properties rather than guessing.",
	}, " ")
}

func BuildUserInput(req domain.GenerateRequest) string {
	var b strings.Builder
	b.WriteString("Content:\n")
	b.WriteString(req.Content)
	b.WriteString("\n\nTask:\n")
	b.WriteString("Generate valid JSON-LD structured data markup for this content. Return it as the schema_markup string in the outer structured JSON response.\n")
	if req.SchemaType != nil {
		b.WriteString("Schema type hint: ")
		b.WriteString(*req.SchemaType)
		b.WriteByte('\n')
	} else {
		b.WriteString("Schema type hint: not provided; infer the most appropriate schema.org @type.\n")
	}
	if req.Entity != nil {
		b.WriteString("Entity/brand hint: ")
		b.WriteString(*req.Entity)
		b.WriteByte('\n')
	}
	if req.URL != nil {
		b.WriteString("Canonical URL hint: ")
		b.WriteString(*req.URL)
		b.WriteByte('\n')
	}
	if req.Language != nil {
		b.WriteString("Language hint: ")
		b.WriteString(*req.Language)
		b.WriteByte('\n')
	}
	return b.String()
}

func BuildRedactedUserInput(req domain.GenerateRequest) string {
	redacted := req
	redacted.Content = RedactedInput
	return BuildUserInput(redacted)
}

func ResponseSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"schema_type", "schema_markup"},
		"properties": map[string]any{
			"schema_type": map[string]any{"type": "string"},
			"schema_markup": map[string]any{
				"type":        "string",
				"description": "A string containing valid JSON-LD. The value is JSON escaped inside this outer JSON response.",
			},
		},
	}
}
