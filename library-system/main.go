package main

import (
	"fmt"

	"library-system/library"
)

func main() {
	lib := library.New()

	must(lib.AddBook(library.Book{
		ISBN:   "978-0134190440",
		Title:  "The Go Programming Language",
		Author: "Alan A. A. Donovan, Brian W. Kernighan",
	}, 3))

	must(lib.AddBook(library.Book{
		ISBN:   "978-0201616224",
		Title:  "The Pragmatic Programmer",
		Author: "Andrew Hunt, David Thomas",
	}, 2))

	fmt.Println("Initial catalog:")
	printBooks(lib.ListBooks())

	must(lib.LoanBook("978-0134190440", "user-123", 2))
	must(lib.LoanBook("978-0201616224", "user-456", 1))

	fmt.Println("\nAfter loans:")
	printBooks(lib.ListBooks())

	must(lib.ReturnBook("978-0134190440", "user-123", 1))
	must(lib.RemoveBook("978-0201616224", 1))

	fmt.Println("\nAfter return + remove:")
	printBooks(lib.ListBooks())
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func printBooks(records []library.BookRecord) {
	for _, r := range records {
		fmt.Printf("- %s | %s | total=%d available=%d loaned=%d\n",
			r.ISBN, r.Title, r.TotalCopies, r.AvailableCopies, r.LoanedCopies)
	}
}

