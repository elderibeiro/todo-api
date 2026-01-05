package todo

import (
	"context"

	"todo-api/internal/domain/todo"
)

type Get struct {
	Repo todo.Repository
}

func (u *Get) Execute(ctx context.Context, id string) (*todo.Todo, error) {
	return u.Repo.Get(ctx, id)
}
