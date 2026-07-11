# go-user-crud

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat&logo=go)

A REST API for user CRUD built in Go for study purposes. The project covers the fundamentals of building HTTP APIs in Go, PostgreSQL integration via pgx, and migration management with tern.

> This project is for study purposes only. The code may contain intentional simplifications.

## About

The goal is to learn in practice how the fundamental building blocks of a REST API work in Go with a real database:

- HTTP handlers and route registration with chi
- JSON body decoding and response encoding
- PostgreSQL connection pooling with pgxpool
- Repository layer separated from HTTP handlers
- Database migrations with tern
- Error handling by layer (repository returns, handler decides)

## Stack

| | |
|---|---|
| [Go](https://go.dev) | Main language |
| [chi](https://github.com/go-chi/chi) | HTTP router |
| [pgx](https://github.com/jackc/pgx) | PostgreSQL driver and connection pool |
| [tern](https://github.com/jackc/tern) | Database migrations |
| [PostgreSQL](https://www.postgresql.org) | Database |

## Project structure

```
go-user-crud/
├── main.go              # Entry point: connects to the database and starts the server on port 3333
├── go.mod
├── go.sum
├── Makefile             # Command shortcuts (e.g. make migrate)
├── api/
│   └── handler.go       # HTTP handlers, DTOs, and route registration
├── repository/
│   └── repository.go    # SQL queries, database structs, and Repository interface
└── migrations/
    ├── tern.conf        # tern database connection config
    └── 001_create_users.sql
```

## Prerequisites

- Go 1.22+
- PostgreSQL running locally
- tern installed: `go install github.com/jackc/tern/v2/cmd/tern@latest`

## Running

```bash
# Clone the repository
git clone https://github.com/your-username/go-user-crud.git
cd go-user-crud

# Install dependencies
go mod tidy

# Configure the database in migrations/tern.conf, then run migrations
cd migrations && tern migrate

# Start the server
cd .. && go run main.go
```

Server starts on port `3333`.

## Endpoints

| Method | Route | Description |
|---|---|---|
| `POST` | `/users` | Create a new user |
| `GET` | `/users/list` | List all users |
| `GET` | `/users/{id}` | Get a user by ID |
| `PUT` | `/users/{id}` | Update a user |
| `DELETE` | `/users/{id}` | Delete a user |

## curl examples

### Create user

```bash
curl -X POST http://localhost:3333/users \
  -H "Content-Type: application/json" \
  -d '{"first_name": "Lucas", "last_name": "Menezes", "biography": "Go Dev"}'
```

### List all users

```bash
curl http://localhost:3333/users/list
```

### Get user by ID

```bash
curl http://localhost:3333/users/1
```

### Update user

```bash
curl -X PUT http://localhost:3333/users/1 \
  -H "Content-Type: application/json" \
  -d '{"first_name": "Lucas", "last_name": "Silva", "biography": "Senior Go Dev"}'
```

### Delete user

```bash
curl -X DELETE http://localhost:3333/users/1
```

## Concepts covered

### Repository layer

The project separates responsibilities into two layers: the handler owns HTTP concerns (decode body, build response, status codes) and the repository owns the database (SQL queries, result mapping). Handlers don't know SQL; the repository doesn't know HTTP.

### Connection pooling with pgxpool

Instead of opening a connection per request, `pgxpool.New` creates a reusable pool. The pool is configured once in `main.go` and injected into the repository.

### Query vs QueryRow vs Exec

- `Query` — for SELECTs returning multiple rows; requires iterating with `rows.Next()`
- `QueryRow` — for SELECTs returning a single row; "not found" surfaces as `pgx.ErrNoRows` from `Scan`
- `Exec` — for INSERT, UPDATE, DELETE with no data to return

### Migrations with tern

Migrations live in `migrations/` as numbered `.sql` files. The `---- create above / drop below ----` separator splits apply and revert SQL. tern tracks applied migrations in the database itself.

### Error handling by layer

The repository returns errors — it doesn't decide what to do with them. The handler inspects the error and picks the appropriate HTTP status:

```go
if errors.Is(err, pgx.ErrNoRows) {
    SendJSON(w, Response{Error: "User not found"}, http.StatusNotFound)
    return
}
if err != nil {
    SendJSON(w, Response{Error: "Something went wrong"}, http.StatusInternalServerError)
    return
}
```
