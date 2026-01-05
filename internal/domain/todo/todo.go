package todo

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"todo-api/internal/errors"
)

type Todo struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

func New(title string) (*Todo, error) {
	if title == "" {
		return nil, errors.New(errors.InvalidTodoTitle, nil)
	}
	return &Todo{
		ID:        generateID(),
		Title:     title,
		Done:      false,
		CreatedAt: time.Now(),
	}, nil
}

func (t *Todo) Complete() error {
	if t.Done {
		return errors.New(errors.TodoAlreadyCompleted, nil)
	}
	t.Done = true
	return nil
}

func generateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}
