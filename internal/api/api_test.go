package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/AugustinMoquin/grocer/internal/store"
)

func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	s, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return New(s)
}

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCreateRoomAndFlow(t *testing.T) {
	h := newTestServer(t)

	rec := do(h, http.MethodPost, "/api/rooms", "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("create room: expected 201, got %d", rec.Code)
	}
	var room struct{ Code string }
	json.Unmarshal(rec.Body.Bytes(), &room)
	if room.Code == "" {
		t.Fatal("expected a room code")
	}

	rec = do(h, http.MethodPost, "/api/rooms/"+room.Code+"/items", `{"name":"Milk","quantity":"2L"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("add item: expected 201, got %d (%s)", rec.Code, rec.Body)
	}

	rec = do(h, http.MethodGet, "/api/rooms/"+room.Code, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get room: expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Milk") {
		t.Errorf("expected Milk in room items, got %s", rec.Body)
	}
}

func TestGetMissingRoom(t *testing.T) {
	if rec := do(newTestServer(t), http.MethodGet, "/api/rooms/NOPE00", ""); rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestAddItemRequiresName(t *testing.T) {
	h := newTestServer(t)
	code := createRoom(t, h)
	if rec := do(h, http.MethodPost, "/api/rooms/"+code+"/items", `{"name":"  "}`); rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for blank name, got %d", rec.Code)
	}
}

func TestCheckAndDeleteItem(t *testing.T) {
	h := newTestServer(t)
	code := createRoom(t, h)

	rec := do(h, http.MethodPost, "/api/rooms/"+code+"/items", `{"name":"Eggs"}`)
	var item store.Item
	json.Unmarshal(rec.Body.Bytes(), &item)

	if rec := do(h, http.MethodPatch, "/api/items/"+itoa(item.ID), `{"checked":true}`); rec.Code != http.StatusNoContent {
		t.Errorf("check item: expected 204, got %d", rec.Code)
	}
	if rec := do(h, http.MethodDelete, "/api/items/"+itoa(item.ID), ""); rec.Code != http.StatusNoContent {
		t.Errorf("delete item: expected 204, got %d", rec.Code)
	}
	if rec := do(h, http.MethodDelete, "/api/items/"+itoa(item.ID), ""); rec.Code != http.StatusNotFound {
		t.Errorf("delete again: expected 404, got %d", rec.Code)
	}
}

func createRoom(t *testing.T, h http.Handler) string {
	t.Helper()
	rec := do(h, http.MethodPost, "/api/rooms", "")
	var room struct{ Code string }
	json.Unmarshal(rec.Body.Bytes(), &room)
	return room.Code
}

func itoa(n int64) string {
	return strconv.FormatInt(n, 10)
}
