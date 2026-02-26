package library

import (
	"errors"
	"fmt"
	"sort"
	"sync"
)

var (
	// ErrNotFound is returned when a book doesn't exist in the catalog.
	ErrNotFound = errors.New("book not found")
	// ErrInsufficientCopies is returned when a request exceeds available copies.
	ErrInsufficientCopies = errors.New("insufficient copies available")
	// ErrActiveLoans is returned when attempting to remove copies while loans exist.
	ErrActiveLoans = errors.New("cannot remove copies while active loans exist")
)

// Book represents a catalog item. We track inventory/loans in Library, not here.
type Book struct {
	ISBN   string
	Title  string
	Author string
}

// BookRecord is a book plus inventory and current loan state.
type BookRecord struct {
	Book
	TotalCopies     int
	AvailableCopies int
	LoanedCopies    int
}

// Library is an in-memory library system.
//
// Data structures:
// - catalog: ISBN -> Book metadata
// - totalCopies: ISBN -> total inventory
// - availableCopies: ISBN -> currently available inventory
// - loans: ISBN -> borrowerID -> copies loaned
type Library struct {
	mu sync.RWMutex

	catalog         map[string]Book
	totalCopies     map[string]int
	availableCopies map[string]int
	loans           map[string]map[string]int
}

func New() *Library {
	return &Library{
		catalog:         map[string]Book{},
		totalCopies:     map[string]int{},
		availableCopies: map[string]int{},
		loans:           map[string]map[string]int{},
	}
}

// AddBook adds a book to the catalog (or updates metadata) and increases inventory by copies.
func (l *Library) AddBook(b Book, copies int) error {
	if b.ISBN == "" {
		return fmt.Errorf("isbn is required")
	}
	if copies <= 0 {
		return fmt.Errorf("copies must be > 0")
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	l.catalog[b.ISBN] = b
	l.totalCopies[b.ISBN] += copies
	l.availableCopies[b.ISBN] += copies
	if _, ok := l.loans[b.ISBN]; !ok {
		l.loans[b.ISBN] = map[string]int{}
	}
	return nil
}

// RemoveBook removes copies from inventory. If total copies becomes 0, it removes the book from the catalog.
//
// Rules:
// - You cannot remove more copies than are currently available.
// - You cannot fully remove a book if it has active loans.
func (l *Library) RemoveBook(isbn string, copies int) error {
	if isbn == "" {
		return fmt.Errorf("isbn is required")
	}
	if copies <= 0 {
		return fmt.Errorf("copies must be > 0")
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if _, ok := l.catalog[isbn]; !ok {
		return ErrNotFound
	}

	available := l.availableCopies[isbn]
	total := l.totalCopies[isbn]
	loaned := total - available

	if copies > available {
		return fmt.Errorf("%w: requested=%d available=%d", ErrInsufficientCopies, copies, available)
	}

	// If removing all copies, ensure no active loans.
	if copies == total && loaned > 0 {
		return fmt.Errorf("%w: loaned=%d", ErrActiveLoans, loaned)
	}

	l.totalCopies[isbn] -= copies
	l.availableCopies[isbn] -= copies

	if l.totalCopies[isbn] == 0 {
		delete(l.catalog, isbn)
		delete(l.totalCopies, isbn)
		delete(l.availableCopies, isbn)
		delete(l.loans, isbn)
	}

	return nil
}

// LoanBook loans copies of a book to a borrower.
func (l *Library) LoanBook(isbn string, borrowerID string, copies int) error {
	if isbn == "" {
		return fmt.Errorf("isbn is required")
	}
	if borrowerID == "" {
		return fmt.Errorf("borrowerID is required")
	}
	if copies <= 0 {
		return fmt.Errorf("copies must be > 0")
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if _, ok := l.catalog[isbn]; !ok {
		return ErrNotFound
	}
	if l.availableCopies[isbn] < copies {
		return fmt.Errorf("%w: requested=%d available=%d", ErrInsufficientCopies, copies, l.availableCopies[isbn])
	}

	l.availableCopies[isbn] -= copies
	if _, ok := l.loans[isbn]; !ok {
		l.loans[isbn] = map[string]int{}
	}
	l.loans[isbn][borrowerID] += copies
	return nil
}

// ReturnBook returns loaned copies from a borrower back to inventory.
func (l *Library) ReturnBook(isbn string, borrowerID string, copies int) error {
	if isbn == "" {
		return fmt.Errorf("isbn is required")
	}
	if borrowerID == "" {
		return fmt.Errorf("borrowerID is required")
	}
	if copies <= 0 {
		return fmt.Errorf("copies must be > 0")
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if _, ok := l.catalog[isbn]; !ok {
		return ErrNotFound
	}

	bm, ok := l.loans[isbn]
	if !ok {
		return fmt.Errorf("no loans for isbn=%s", isbn)
	}
	loaned := bm[borrowerID]
	if loaned < copies {
		return fmt.Errorf("cannot return more than loaned: requested=%d loaned=%d", copies, loaned)
	}

	bm[borrowerID] -= copies
	if bm[borrowerID] == 0 {
		delete(bm, borrowerID)
	}
	l.availableCopies[isbn] += copies
	return nil
}

// GetBookRecord returns the current record for a single ISBN.
func (l *Library) GetBookRecord(isbn string) (BookRecord, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	b, ok := l.catalog[isbn]
	if !ok {
		return BookRecord{}, ErrNotFound
	}
	total := l.totalCopies[isbn]
	available := l.availableCopies[isbn]

	return BookRecord{
		Book:            b,
		TotalCopies:     total,
		AvailableCopies: available,
		LoanedCopies:    total - available,
	}, nil
}

// ListBooks returns records for all books (sorted by ISBN).
func (l *Library) ListBooks() []BookRecord {
	l.mu.RLock()
	defer l.mu.RUnlock()

	isbns := make([]string, 0, len(l.catalog))
	for isbn := range l.catalog {
		isbns = append(isbns, isbn)
	}
	sort.Strings(isbns)

	out := make([]BookRecord, 0, len(isbns))
	for _, isbn := range isbns {
		b := l.catalog[isbn]
		total := l.totalCopies[isbn]
		available := l.availableCopies[isbn]
		out = append(out, BookRecord{
			Book:            b,
			TotalCopies:     total,
			AvailableCopies: available,
			LoanedCopies:    total - available,
		})
	}
	return out
}
