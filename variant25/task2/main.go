package main

import (
	"errors"
	"fmt"
	"sort"

	"github.com/karakat111/ap1-assignment1/task2/catalog"
)

func printBooks(books []catalog.Book) {
	for _, b := range books {
		status := "available"
		if !b.Available {
			status = "borrowed"
		}
		fmt.Printf("#%d %s %s %d %s %v\n", b.ID, b.Title, b.Author, b.Year, status, b.Tags)
	}
}

func add(s catalog.Store, b catalog.Book) {
	id, err := s.Add(b)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("added", id, b.Title)
}

func main() {
	var store catalog.Store = catalog.NewMemoryStore()

	tags := []string{"go", "beginner"}
	add(store, catalog.Book{Title: "The Gopher's Handbook", Author: "A. Gopher", Year: 2026, Tags: tags})
	add(store, catalog.Book{Title: "Web Apps with Gin", Author: "D. Coder", Year: 2024, Tags: []string{"go", "web"}})
	add(store, catalog.Book{Title: "", Author: "Nobody", Year: 2020})
	add(store, catalog.Book{Title: "Concurrency in Practice", Author: "A. Gopher", Year: 2019, Tags: []string{"go", "concurrency"}})
	add(store, catalog.Book{Title: "SQL for Everyone", Author: "B. Data", Year: 2021, Tags: []string{"databases"}})

	// меняем свой срез: книга в хранилище не должна измениться
	tags[0] = "CHANGED"

	fmt.Println("list:")
	printBooks(store.List())

	fmt.Printf("search %q:\n", "gopher")
	printBooks(catalog.Search(store, "gopher"))

	index := catalog.TagIndex(store)
	names := make([]string, 0, len(index))
	for name := range index {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Println("tag", name, index[name])
	}

	fmt.Println("borrow 2:", catalog.Borrow(store, 2))
	fmt.Println("borrow 2:", catalog.Borrow(store, 2))
	fmt.Println("return 2:", catalog.Return(store, 2))
	fmt.Println("delete 4:", store.Delete(4))

	_, err := store.Get(4)
	fmt.Println("get 4:", err, "| is ErrNotFound:", errors.Is(err, catalog.ErrNotFound))
	fmt.Println("borrow 9:", catalog.Borrow(store, 9))

	fmt.Println("final list:")
	printBooks(store.List())
}
