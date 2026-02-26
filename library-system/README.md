## Library System (Go)

Simple in-memory library system with methods to:
- add books (and copies)
- remove books (and copies)
- loan books to borrowers
- return loaned books

### Run

```bash
go run .
```

### Core code

The main implementation is in `library/library.go` as a `Library` type with:
- a catalog keyed by ISBN
- inventory counters (total + available)
- per-book per-borrower loan tracking

