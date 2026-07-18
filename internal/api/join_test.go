package api

import (
	"net/http"
	"strings"
	"testing"
)

// Codes are shared out loud, so joining should be case-insensitive.
func TestJoinIsCaseInsensitive(t *testing.T) {
	h := newTestServer(t)
	code := createRoom(t, h)

	rec := do(h, http.MethodGet, "/api/rooms/"+strings.ToLower(code), "")
	if rec.Code != http.StatusOK {
		t.Errorf("lowercase code should resolve, got %d", rec.Code)
	}
}
