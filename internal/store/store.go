package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"time"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("not found")

const schema = `
CREATE TABLE IF NOT EXISTS rooms (
    code       TEXT PRIMARY KEY,
    created_at TIMESTAMP NOT NULL
);
CREATE TABLE IF NOT EXISTS items (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    room_code  TEXT NOT NULL REFERENCES rooms(code) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    quantity   TEXT NOT NULL DEFAULT '',
    checked    INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS items_room_idx ON items(room_code);
`

type Item struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Quantity string `json:"quantity"`
	Checked  bool   `json:"checked"`
}

type Store struct {
	db *sql.DB
}

func Open(dsn string) (*Store, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

const codeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // no easily-confused chars

// CreateRoom generates a unique room code.
func (s *Store) CreateRoom(ctx context.Context) (string, error) {
	for attempt := 0; attempt < 5; attempt++ {
		code := randomCode(6)
		_, err := s.db.ExecContext(ctx,
			"INSERT INTO rooms (code, created_at) VALUES (?, ?)", code, time.Now().UTC())
		if err == nil {
			return code, nil
		}
	}
	return "", errors.New("could not allocate a unique room code")
}

func (s *Store) RoomExists(ctx context.Context, code string) (bool, error) {
	var one int
	err := s.db.QueryRowContext(ctx, "SELECT 1 FROM rooms WHERE code = ?", code).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) AddItem(ctx context.Context, code, name, quantity string) (*Item, error) {
	ok, err := s.RoomExists(ctx, code)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotFound
	}
	res, err := s.db.ExecContext(ctx,
		"INSERT INTO items (room_code, name, quantity, created_at) VALUES (?, ?, ?, ?)",
		code, name, quantity, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Item{ID: id, Name: name, Quantity: quantity, Checked: false}, nil
}

func (s *Store) ListItems(ctx context.Context, code string) ([]Item, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, name, quantity, checked FROM items WHERE room_code = ? ORDER BY id", code)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []Item{}
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.Name, &it.Quantity, &it.Checked); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (s *Store) SetChecked(ctx context.Context, id int64, checked bool) error {
	res, err := s.db.ExecContext(ctx, "UPDATE items SET checked = ? WHERE id = ?", checked, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteItem(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM items WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func randomCode(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	for i := range b {
		b[i] = codeAlphabet[int(b[i])%len(codeAlphabet)]
	}
	return string(b)
}
