# pureapi-mysql

MySQL-specific configuration, DSN generation, error checking, and query
building for the pureapi framework.

## Install

```go
import (
  "github.com/aatuh/pureapi-mysql/config"
  "github.com/aatuh/pureapi-mysql/errorchecker"
  "github.com/aatuh/pureapi-mysql/query"
)
```

## Quick start

### Configuration and DSN

```go
// TCP connection
cfg := config.DefaultTCPConfig("user", "password", "database")
dsn, err := config.DSN(*cfg)
if err != nil { /* handle */ }

// Unix socket connection
cfg := config.DefaultUnixConfig("user", "password", "database", "/var/run/mysqld", "mysqld.sock")

// Custom config
cfg := &database.ConnectConfig{
  Driver:          "mysql",
  User:            "user",
  Password:        "password",
  Database:        "app",
  Host:            "localhost",
  Port:            3306,
  ConnectionType:  "tcp",
  Parameters:      "parseTime=true",
}
```

### Error checking

```go
checker := errorchecker.NewErrorChecker()

_, err := db.Exec("INSERT INTO users (email) VALUES (?)", "user@example.com")
if err != nil {
  err = checker.Check(err)
  if errors.Is(err, db.ErrDuplicateEntry) {
    // Handle duplicate key error (1062)
  } else if errors.Is(err, db.ErrForeignConstraint) {
    // Handle foreign key constraint (1452)
  }
}
```

### Query building

```go
q := &query.Query{}

// Insert
sql, vals := q.Insert("users", func() ([]string, []any) {
  return []string{"name", "email"}, []any{"John", "john@example.com"}
})

// Select with joins and conditions
sql, vals := q.Select("users u", []string{"u.id", "u.name", "p.title"}).
  Join("profiles p", "u.id = p.user_id").
  Where("u.email", "=", "john@example.com").
  OrderBy("u.created_at DESC").
  Limit(10).
  Build()

// Update with conditions
sql, vals := q.Update("users", map[string]any{"name": "Jane"}).
  Where("id", "=", 1).
  Build()
```

## Features

- **Config**: TCP and Unix socket connection support
- **DSN**: Connection string generation for both connection types
- **Error checking**: Maps MySQL error codes to framework error types
- **Query builder**: Type-safe SQL generation with JOIN, ORDER BY, LIMIT support

## Notes

- Default TCP config uses `parseTime=true` parameter
- Error checker maps MySQL error codes (1062, 1452) to framework errors
- Query builder supports complex queries with JOINs and aggregations
