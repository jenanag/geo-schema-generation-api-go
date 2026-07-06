package common

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCaptureResponseBodyCapturesAndRestoresBody(t *testing.T) {
	resp := &http.Response{Body: io.NopCloser(strings.NewReader("raw body"))}
	var raw string

	got, err := CaptureResponseBody(resp, &raw)

	require.NoError(t, err)
	require.Same(t, resp, got)
	require.Equal(t, "raw body", raw)
	restored, err := io.ReadAll(got.Body)
	require.NoError(t, err)
	require.Equal(t, "raw body", string(restored))
}

func TestCaptureResponseBodyHandlesNil(t *testing.T) {
	got, err := CaptureResponseBody(nil, nil)
	require.NoError(t, err)
	require.Nil(t, got)

	resp := &http.Response{}
	got, err = CaptureResponseBody(resp, nil)
	require.NoError(t, err)
	require.Same(t, resp, got)
}
