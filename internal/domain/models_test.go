package domain

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAppErrorHelpers(t *testing.T) {
	base := errors.New("base")
	err := NewError(CodeInvalidProvider, "unsupported", base)

	require.Contains(t, err.Error(), CodeInvalidProvider)
	require.ErrorIs(t, err, base)
	require.Equal(t, CodeInvalidProvider, ErrorCode(err))
}

func TestProviderDebugHelpers(t *testing.T) {
	debug := &DebugInfo{ProviderRawResponse: "raw", ProviderRequestPayload: "payload", DurationMS: 12}
	err := NewProviderDebugError(CodeMalformedProviderResponse, "bad", errors.New("parse"), debug)

	require.Equal(t, "raw", ProviderRawResponse(err))
	got := ProviderDebugInfo(err)
	require.NotNil(t, got)
	require.Equal(t, "payload", got.ProviderRequestPayload)
	require.Equal(t, int64(12), got.DurationMS)
}

func TestProviderDebugHelpersFallbacks(t *testing.T) {
	require.Empty(t, ProviderRawResponse(errors.New("plain")))
	require.Nil(t, ProviderDebugInfo(errors.New("plain")))
	require.Equal(t, CodeProviderTimeout, ErrorCode(context.DeadlineExceeded))
	require.Equal(t, CodeInternalError, ErrorCode(errors.New("plain")))
}

func TestHTTPStatusForCode(t *testing.T) {
	require.Equal(t, http.StatusBadRequest, HTTPStatusForCode(CodeValidationError))
	require.Equal(t, http.StatusBadRequest, HTTPStatusForCode(CodeInvalidProvider))
	require.Equal(t, http.StatusBadGateway, HTTPStatusForCode(CodeProviderUnavailable))
	require.Equal(t, http.StatusBadGateway, HTTPStatusForCode(CodeMalformedProviderResponse))
	require.Equal(t, http.StatusGatewayTimeout, HTTPStatusForCode(CodeProviderTimeout))
	require.Equal(t, http.StatusInternalServerError, HTTPStatusForCode(CodeInternalError))
}

func TestProviderDebugInfoNoData(t *testing.T) {
	err := &AppError{Code: CodeInternalError, Metadata: ProviderMetadata{Duration: 0 * time.Millisecond}}
	require.Nil(t, ProviderDebugInfo(err))
}
