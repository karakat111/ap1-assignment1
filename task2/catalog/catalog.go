// Package catalog хранит книги в памяти.
package catalog

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// ErrNotFound возвращается, когда книги с таким ID нет.
var ErrNotFound = errors.New("book not found")

const minYear, maxYear = 1450, 2026

// Book описывает одну книгу.
type Book struct {
	ID        int
	Title     string
	Author    string
	Year      int
	Tags      []string
	Available bool
}

// Store задаёт операции хранилища.
type Store interface {
	Add(b Book) (int, error)
	Get(id int) (Book, error)
	List() []Book // sorted by ID
	Update(b Book) error
	Delete(id int) error
}

// MemoryStore хранит книги в map.
type MemoryStore struct {
	books  map[int]Book
	nextID int
}

// проверка на этапе компиляции, что MemoryStore реализует Store
var _ Store = (*MemoryStore)(nil)

// NewMemoryStore создаёт пустое хранилище.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{books: make(map[int]Book), nextID: 1}
}

// clone копирует срез Tags, чтобы хранилище не делило его с вызывающим кодом.
func clone(b Book) Book {
	b.Tags = append([]string(nil), b.Tags...)
	return b
}

func validate(b Book) error {
	if strings.TrimSpace(b.Title) == "" {
		return errors.New("title must not be empty")
	}
	if strings.TrimSpace(b.Author) == "" {
		return errors.New("author must not be empty")
	}
	if b.Year < minYear || b.Year > maxYear {
		return fmt.Errorf("year %d out of range %d-%d", b.Year, minYear, maxYear)
	}
	return nil
}

// Add проверяет книгу, выдаёт ей ID и сохраняет.
func (s *MemoryStore) Add(b Book) (int, error) {
	if err := validate(b); err != nil {
		return 0, fmt.Errorf("add: %w", err)
	}
	b.ID = s.nextID
	b.Available = true
	s.books[b.ID] = clone(b)
	s.nextID++
	return b.ID, nil
}

// Get возвращает копию книги.
func (s *MemoryStore) Get(id int) (Book, error) {
	b, ok := s.books[id]
	if !ok {
		return Book{}, fmt.Errorf("get %d: %w", id, ErrNotFound)
	}
	return clone(b), nil
}

// List возвращает копии всех книг по возрастанию ID.
func (s *MemoryStore) List() []Book {
	list := make([]Book, 0, len(s.books))
	for _, b := range s.books {
		list = append(list, clone(b))
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list
}

// Update заменяет существующую книгу.
func (s *MemoryStore) Update(b Book) error {
	if _, ok := s.books[b.ID]; !ok {
		return fmt.Errorf("update %d: %w", b.ID, ErrNotFound)
	}
	if err := validate(b); err != nil {
		return fmt.Errorf("update %d: %w", b.ID, err)
	}
	s.books[b.ID] = clone(b)
	return nil
}

// Delete удаляет книгу.
func (s *MemoryStore) Delete(id int) error {
	if _, ok := s.books[id]; !ok {
		return fmt.Errorf("delete %d: %w", id, ErrNotFound)
	}
	delete(s.books, id)
	return nil
}

// Search ищет по названию и автору без учёта регистра.
func Search(s Store, query string) []Book {
	q := strings.ToLower(query)
	found := []Book{}
	for _, b := range s.List() {
		if strings.Contains(strings.ToLower(b.Title), q) ||
			strings.Contains(strings.ToLower(b.Author), q) {
			found = append(found, b)
		}
	}
	return found
}

// TagIndex строит индекс: тег -> ID книг.
func TagIndex(s Store) map[string][]int {
	index := make(map[string][]int)
	for _, b := range s.List() {
		seen := make(map[string]bool)
		for _, tag := range b.Tags {
			if !seen[tag] {
				seen[tag] = true
				index[tag] = append(index[tag], b.ID)
			}
		}
	}
	return index
}

// Borrow выдаёт книгу.
func Borrow(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("borrow: %w", err)
	}
	if !b.Available {
		return fmt.Errorf("borrow: book %d is already borrowed", id)
	}
	b.Available = false
	return s.Update(b)
}

// Return принимает книгу обратно.
func Return(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("return: %w", err)
	}
	if b.Available {
		return fmt.Errorf("return: book %d is not borrowed", id)
	}
	b.Available = true
	return s.Update(b)
}
