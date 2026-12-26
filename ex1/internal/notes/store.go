package notes

import (
	"strings"
	"sync"
)

type Note struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type Store struct {
	mu     sync.RWMutex
	notes  map[int]Note
	nextID int
}

type CreateParams struct {
	Title       string
	Description string
}

func NewStore() *Store {
	newStore := make(map[int]Note)

	return &Store{
		notes:  newStore,
		nextID: 1,
	}
}

func (s *Store) Create(params CreateParams) Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	note := Note{
		ID:          s.nextID,
		Title:       params.Title,
		Description: params.Description,
	}

	s.notes[note.ID] = note
	s.nextID++

	return note
}

func (s *Store) List(title string) []Note {
	notes := []Note{}

	for _, note := range s.notes {
		if strings.Contains(note.Title, title) {
			notes = append(notes, note)
		}
	}

	return notes
}

func (s *Store) GetByID(id int) (Note, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	note, ok := s.notes[id]

	return note, ok

}
