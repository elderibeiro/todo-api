package todo

import (
	"context"

	"todo-api/internal/domain/todo"
)

type List struct {
	Repo todo.Repository
}

func (u *List) Execute(ctx context.Context) ([]*todo.Todo, error) {
	return u.Repo.List(ctx)
}
