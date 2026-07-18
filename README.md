# grocer

[![CI](https://github.com/AugustinMoquin/grocer/actions/workflows/ci.yml/badge.svg)](https://github.com/AugustinMoquin/grocer/actions/workflows/ci.yml)

A shareable grocery list — no accounts. Create a list, get a 6-character room
code, and anyone with the code edits the same list. Changes sync by polling, so
a couple can shop off the same list from two phones.

Go backend with SQLite (pure-Go driver, no cgo), React frontend.

## Endpoints

| Method | Path                       | Description              |
| ------ | -------------------------- | ------------------------ |
| POST   | `/api/rooms`               | Create a list, get code  |
| GET    | `/api/rooms/{code}`        | Fetch a list and items   |
| POST   | `/api/rooms/{code}/items`  | Add an item              |
| PATCH  | `/api/items/{id}`          | Check / uncheck an item  |
| DELETE | `/api/items/{id}`          | Remove an item           |

Room codes use an ambiguity-free alphabet (no `0`/`O`, `1`/`I`) and are matched
case-insensitively so they're easy to share out loud.

## Run

```sh
go run ./cmd/server            # :8080, writes grocer.db
cd web && npm install && npm run dev   # http://localhost:5173
```

The list code lives in the URL hash (`#/ABC123`), so sharing the link shares the
list.

## Test

```sh
go test ./...   # uses in-memory SQLite
```

## Config

| Env       | Default     |
| --------- | ----------- |
| `PORT`    | `8080`      |
| `DB_PATH` | `grocer.db` |
