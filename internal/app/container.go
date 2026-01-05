package app

import (
	"net/http"

	"todo-api/internal/infra/file"
	"todo-api/internal/log"
	transport "todo-api/internal/transport/http"
	"todo-api/internal/usecase/todo"
)

type Container struct {
	Router http.Handler
	repo   *file.TodoRepository
}

func NewContainer() (*Container, error) {
	// Infrastructure
	logger := log.NewSlogLogger()

	repo, err := file.NewTodoRepository("data/todos.json")
	if err != nil {
		return nil, err
	}

	// Use Cases
	helper := &transport.Handler{
		Create: &todo.Create{Repo: repo},
		Get:    &todo.Get{Repo: repo},
		List:   &todo.List{Repo: repo},
		Update: &todo.Update{Repo: repo},
		Delete: &todo.Delete{Repo: repo},
		Logger: logger,
	}

	// Router
	router := transport.NewRouter(helper)

	return &Container{
		Router: router,
		repo:   repo,
	}, nil
}

func (c *Container) Close() error {
	return c.repo.Close()
}
