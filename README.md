# README

```Shell
protoc -I=proto -I="C:\protoc\include" --go_out=paths=source_relative:./proto --go-grpc_out=paths=source_relative:./proto proto/todo.proto
```

## packages

```bash
# database driver and pool
go get github.com/jackc/pgx/v5
go get github.com/jackc/pgx/v5/stdlib    # optional if using database/sql compatibility

# or if you prefer database/sql with pgx driver:
# go get github.com/jackc/pgx/v5

# sqlc (code generation - installed as tool, not liberal go get)
# migration runner client (if you want in Go)
go get github.com/golang-migrate/migrate/v4

# optional: sqlx if you want helper but not using sqlc
go get github.com/jmoiron/sqlx

# logging / env helpers
go get github.com/rs/zerolog
go get github.com/joho/godotenv

# if you use sqlc generated code, they are plain go types and use "database/sql" or pgx types.

```

## Dev tools
```bash
# protoc toolchain (if not installed) - system package (not via go)
# protoc-gen-go and grpc plugin
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# sqlc - generate type-safe DB code from SQL
# follow sqlc install (binary):
go install github.com/kyleconroy/sqlc/cmd/sqlc@latest

# golang-migrate for migrations
go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest

```


```bash
go install -tags "postgres,mysql" github.com/golang-migrate/migrate/v4/cmd/migrate@latest

export DATABASE_URL="postgres://todo:todo@localhost:5432/todo_db?sslmode=disable"
migrate -path db/migrations -database "${DATABASE_URL}" up

```