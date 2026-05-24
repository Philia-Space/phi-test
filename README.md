# phi-test

Testing toolkit for Philia Space services.

## Packages

| Package | Purpose |
|---------|---------|
| `phi-test/mocks` | Reusable mocks of `phi-core` interfaces (e.g. `MockEventStream`). |
| `phi-test/http` | Helpers for constructing authenticated/anonymous `*http.Request` objects with the same `middleware.Claims` context that `AuthJWKS` produces in production. |
| `phi-test/assert` | Assertions tailored to the `transport.Response` envelope (`Success`, `ErrorCode`, `DataAs`, `Status`). |

## Usage

```go
import (
    "testing"
    "net/http/httptest"

    testhttp "github.com/philiaspace/phi-test/http"
    testassert "github.com/philiaspace/phi-test/assert"
    "github.com/philiaspace/phi-test/mocks"
)

func TestCreateBoard(t *testing.T) {
    bus := mocks.NewMockEventStream()
    // ... build handler with bus ...

    req := testhttp.NewAuthedRequest("POST", "/boards", "user_1", map[string]string{
        "name": "My Board",
    })
    rec := httptest.NewRecorder()

    handler.ServeHTTP(rec, req)

    testassert.Status(t, rec, 201)
    testassert.Success(t, rec)

    if got := bus.PublishedTypes(); len(got) == 0 || got[0] != "board.created" {
        t.Errorf("expected board.created event, got %v", got)
    }
}
```

## Design

- **Service-specific mocks** (e.g. mock board repositories) live under each
  service's `tests/` folder, not here, to avoid circular dependencies.
- This package only provides mocks for **library-level** interfaces
  (`event.Stream`, transport helpers, middleware context) that every
  service uses.
