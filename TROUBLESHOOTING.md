# TROUBLESHOOTING.md

# Go REST API Troubleshooting Notes

## 1. Nil Pointer Dereference

### Error

```bash
panic: runtime error: invalid memory address or nil pointer dereference
```

### Cause

Used:

```go
DB, err := sql.Open(...)
```

instead of:

```go
DB, err = sql.Open(...)
```

`:=` created a new local `DB` variable, so global `DB` remained `nil`.

### Fix

```go
var err error
DB, err = sql.Open("sqlite", "api.db")
```

---

## 2. CGO SQLite Error

### Error

```bash
Binary was compiled with 'CGO_ENABLED=0'
```

### Cause

`github.com/mattn/go-sqlite3` requires:
- CGO
- GCC compiler

Windows setup did not have GCC installed.

---

## 3. Final Fix

Replaced:

```go
github.com/mattn/go-sqlite3
```

with:

```go
modernc.org/sqlite
```

because it is a pure Go SQLite driver and does not require:
- CGO
- GCC
- C compiler

---

## 4. Driver Changes

### Old

```go
import _ "github.com/mattn/go-sqlite3"

sql.Open("sqlite3", "api.db")
```

### New

```go
import _ "modernc.org/sqlite"

sql.Open("sqlite", "api.db")
```

---

## 5. Learnings

- `:=` creates new variables
- `=` updates existing variables
- Nil pointer panic usually means object was not initialized
- Some Go libraries require CGO
- Pure Go libraries are easier on Windows

---

## Useful Commands

```bash
go run .
```

```bash
go get modernc.org/sqlite
```

```powershell
$env:CGO_ENABLED=1
```