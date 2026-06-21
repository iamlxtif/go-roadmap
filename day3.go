package main

import "fmt"

type Book struct {
	Title string
	Author string
	Pages int
	Read bool
}

func (b *Book) MarkAsRead() {
	b.Read = true
}

func filterUnread(books []Book) []Book {
	filteredBooks := []Book{}
	for _, book := range books {
		if !book.Read {
			filteredBooks = append(filteredBooks, book)
		}
	}
	return filteredBooks
}

func main() {
	books := []Book{
		{Title: "The Pragmatic Programmer", Author: "David Thomas", Pages: 352, Read: false},
		{Title: "Clean Code", Author: "Robert Martin", Pages: 464, Read: false},
		{Title: "The Go Programming Language", Author: "Alan Donovan", Pages: 380, Read: false},
		{Title: "Designing Data-Intensive Applications", Author: "Martin Kleppmann", Pages: 590, Read: false},
	}

	books[0].MarkAsRead()
	books[2].MarkAsRead()

	fmt.Println(filterUnread(books))
}