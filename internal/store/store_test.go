package store

import (
	"context"
	"errors"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestCreateRoomAndAddItems(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)

	code, err := s.CreateRoom(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != 6 {
		t.Fatalf("expected 6-char code, got %q", code)
	}

	if _, err := s.AddItem(ctx, code, "Milk", "2L"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddItem(ctx, code, "Eggs", "12"); err != nil {
		t.Fatal(err)
	}

	items, err := s.ListItems(ctx, code)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].Name != "Milk" || items[0].Checked {
		t.Errorf("unexpected first item: %+v", items[0])
	}
}

func TestAddItemToMissingRoom(t *testing.T) {
	if _, err := newTestStore(t).AddItem(context.Background(), "ZZZZZZ", "x", ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestCheckAndDelete(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)
	code, _ := s.CreateRoom(ctx)
	item, _ := s.AddItem(ctx, code, "Bread", "1")

	if err := s.SetChecked(ctx, item.ID, true); err != nil {
		t.Fatal(err)
	}
	items, _ := s.ListItems(ctx, code)
	if !items[0].Checked {
		t.Error("item should be checked")
	}

	if err := s.DeleteItem(ctx, item.ID); err != nil {
		t.Fatal(err)
	}
	if items, _ := s.ListItems(ctx, code); len(items) != 0 {
		t.Errorf("expected empty list after delete, got %d", len(items))
	}

	if err := s.DeleteItem(ctx, 9999); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound deleting missing item, got %v", err)
	}
}
