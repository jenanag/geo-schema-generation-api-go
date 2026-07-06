package common

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"geo-schema-generation-api-go/internal/domain"
)

type ProviderResponse struct {
	SchemaType   string `json:"schema_type"`
	SchemaMarkup string `json:"schema_markup"`
}

func ParseProviderResponse(body string) (domain.SchemaResult, error) {
	decoder := json.NewDecoder(bytes.NewBufferString(body))
	decoder.DisallowUnknownFields()
	var parsed ProviderResponse
	if err := decoder.Decode(&parsed); err != nil {
		return domain.SchemaResult{}, err
	}
	if err := ensureEOF(decoder); err != nil {
		return domain.SchemaResult{}, err
	}

	schemaType := strings.TrimSpace(parsed.SchemaType)
	schemaMarkup := strings.TrimSpace(parsed.SchemaMarkup)
	if schemaType == "" {
		return domain.SchemaResult{}, fmt.Errorf("schema_type is required")
	}
	if schemaMarkup == "" {
		return domain.SchemaResult{}, fmt.Errorf("schema_markup is required")
	}
	if !json.Valid([]byte(schemaMarkup)) {
		return domain.SchemaResult{}, fmt.Errorf("schema_markup is not valid JSON")
	}

	return domain.SchemaResult{SchemaType: schemaType, SchemaMarkup: schemaMarkup}, nil
}

func ensureEOF(decoder *json.Decoder) error {
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return fmt.Errorf("unexpected trailing data")
	} else if !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}
