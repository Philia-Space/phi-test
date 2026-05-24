// Package http provides HTTP test helpers for Philia Space services.
package http

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	stdhttp "net/http"
	"net/http/httptest"

	middleware "github.com/philiaspace/phi-middleware"
)

// NewAuthedRequest builds an httptest.NewRequest with JWT claims injected
// into the request context, simulating what middleware.AuthJWKS would do.
//
// Use this in handler tests when you want to bypass actual JWT validation
// but still exercise downstream code that reads middleware.GetUserFromContext.
//
// body may be nil, a []byte, an io.Reader, or any value that will be JSON-encoded.
func NewAuthedRequest(method, target, userID string, body interface{}) *stdhttp.Request {
	var reader io.Reader
	switch b := body.(type) {
	case nil:
		reader = nil
	case []byte:
		reader = bytes.NewReader(b)
	case io.Reader:
		reader = b
	default:
		buf, err := json.Marshal(body)
		if err != nil {
			// Fallback: empty body. Tests should pass valid JSON-encodable values.
			reader = nil
		} else {
			reader = bytes.NewReader(buf)
		}
	}

	req := httptest.NewRequest(method, target, reader)
	if reader != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	claims := &middleware.Claims{
		UserID:    userID,
		Username:  userID, // best-effort default
		Name:      userID,
		Roles:     []string{"user"},
		TokenType: "access",
	}
	ctx := context.WithValue(req.Context(), middleware.ContextKey{}, claims)
	return req.WithContext(ctx)
}

// NewAnonRequest builds a request WITHOUT any auth context — useful for testing
// 401 responses.
func NewAnonRequest(method, target string, body interface{}) *stdhttp.Request {
	var reader io.Reader
	switch b := body.(type) {
	case nil:
		reader = nil
	case []byte:
		reader = bytes.NewReader(b)
	case io.Reader:
		reader = b
	default:
		buf, _ := json.Marshal(body)
		reader = bytes.NewReader(buf)
	}
	req := httptest.NewRequest(method, target, reader)
	if reader != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req
}
