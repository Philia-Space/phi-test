// Package assert provides assertion helpers tailored to Philia Space's
// standard transport.Response envelope shape.
package assert

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/philiaspace/phi-core/transport"
)

// Envelope decodes the recorded response body into a transport.Response,
// failing the test on parse errors.
func Envelope(t *testing.T, rec *httptest.ResponseRecorder) transport.Response {
	t.Helper()
	var r transport.Response
	body := rec.Body.Bytes()
	if len(body) == 0 {
		t.Fatalf("envelope: response body is empty (status=%d)", rec.Code)
	}
	if err := json.Unmarshal(body, &r); err != nil {
		t.Fatalf("envelope: failed to decode response body: %v\nbody=%s", err, string(body))
	}
	return r
}

// Success asserts the response envelope indicates success and returns the data field.
func Success(t *testing.T, rec *httptest.ResponseRecorder) interface{} {
	t.Helper()
	env := Envelope(t, rec)
	if !env.Success {
		t.Fatalf("expected Success=true, got Success=false err=%+v (status=%d)", env.Error, rec.Code)
	}
	if env.Error != nil {
		t.Fatalf("expected no Error on success envelope, got %+v", env.Error)
	}
	return env.Data
}

// Status asserts the recorded HTTP status equals want.
func Status(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Errorf("status: got %d want %d (body=%s)", rec.Code, want, rec.Body.String())
	}
}

// ErrorCode asserts the response envelope is an error with the given code.
func ErrorCode(t *testing.T, rec *httptest.ResponseRecorder, wantCode string) {
	t.Helper()
	env := Envelope(t, rec)
	if env.Success {
		t.Fatalf("expected Success=false, got Success=true data=%+v", env.Data)
	}
	if env.Error == nil {
		t.Fatal("expected Error envelope, got nil")
	}
	if env.Error.Code != wantCode {
		t.Errorf("error code: got %s want %s", env.Error.Code, wantCode)
	}
}

// DataAs decodes env.Data into the provided pointer. Convenient for typed
// asserts on response bodies.
func DataAs(t *testing.T, rec *httptest.ResponseRecorder, out interface{}) {
	t.Helper()
	env := Envelope(t, rec)
	if !env.Success {
		t.Fatalf("DataAs called on error envelope: %+v", env.Error)
	}
	buf, err := json.Marshal(env.Data)
	if err != nil {
		t.Fatalf("DataAs: re-marshal data: %v", err)
	}
	if err := json.Unmarshal(buf, out); err != nil {
		t.Fatalf("DataAs: decode into %T: %v", out, err)
	}
}
