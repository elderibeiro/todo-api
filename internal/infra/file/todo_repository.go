package file

import (
	"context"
	"encoding/json"
	"os"
	"sync"
	"syscall"
	"time"

	"todo-api/internal/domain/todo"
	"todo-api/internal/errors"
)

type TodoRepository struct {
	filePath string
	mu       sync.Mutex
	file     *os.File
}

type todoData struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

func NewTodoRepository(filePath string) (*TodoRepository, error) {
	// Create file if not exists
	f, err := os.OpenFile(filePath, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return nil, err
	}
	f.Close()

	return &TodoRepository{
		filePath: filePath,
	}, nil
}

func (r *TodoRepository) withLock(action func(map[string]*todo.Todo) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Open file
	f, err := os.OpenFile(r.filePath, os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	// Apply OS lock
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(f.Fd()), syscall.LOCK_UN)

	// Read content
	todos := make(map[string]*todo.Todo)
	var dataList []todoData

	stat, err := f.Stat()
	if err != nil {
		return err
	}

	if stat.Size() > 0 {
		if err := json.NewDecoder(f).Decode(&dataList); err != nil {
			return err
		}
		for _, d := range dataList {
			todos[d.ID] = &todo.Todo{
				ID:        d.ID,
				Title:     d.Title,
				Done:      d.Done,
				CreatedAt: d.CreatedAt,
			}
		}
	}

	// Perform action
	if err := action(todos); err != nil {
		return err
	}

	// Prepare data for save
	var saveData []todoData
	for _, t := range todos {
		saveData = append(saveData, todoData{
			ID:        t.ID,
			Title:     t.Title,
			Done:      t.Done,
			CreatedAt: t.CreatedAt,
		})
	}

	// Write back
	if err := f.Truncate(0); err != nil {
		return err
	}
	if _, err := f.Seek(0, 0); err != nil {
		return err
	}

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(saveData)
}

func (r *TodoRepository) Save(ctx context.Context, t *todo.Todo) error {
	return r.withLock(func(todos map[string]*todo.Todo) error {
		todos[t.ID] = t
		return nil
	})
}

func (r *TodoRepository) Get(ctx context.Context, id string) (*todo.Todo, error) {
	var found *todo.Todo
	err := r.withLock(func(todos map[string]*todo.Todo) error {
		t, ok := todos[id]
		if !ok {
			return errors.New(errors.TodoNotFound, nil)
		}
		found = t
		return nil
	})
	return found, err
}

func (r *TodoRepository) List(ctx context.Context) ([]*todo.Todo, error) {
	var list []*todo.Todo
	err := r.withLock(func(todos map[string]*todo.Todo) error {
		for _, t := range todos {
			list = append(list, t)
		}
		return nil
	})
	return list, err
}

func (r *TodoRepository) Update(ctx context.Context, t *todo.Todo) error {
	return r.withLock(func(todos map[string]*todo.Todo) error {
		if _, ok := todos[t.ID]; !ok {
			return errors.New(errors.TodoNotFound, nil)
		}
		todos[t.ID] = t
		return nil
	})
}

func (r *TodoRepository) Delete(ctx context.Context, id string) error {
	return r.withLock(func(todos map[string]*todo.Todo) error {
		if _, ok := todos[id]; !ok {
			return errors.New(errors.TodoNotFound, nil)
		}
		delete(todos, id)
		return nil
	})
}

func (r *TodoRepository) Close() error {
	// Nothing to close as we open/close file per operation for robust file locking on demand
	// In a high throughput persistent connection scenario we might keep fd open, but
	// for this prompt's separate "Process-safe" pattern, opening/locking/closing per request
	// (or batch) is safer for concurrent CLI access demonstration.
	return nil
}
