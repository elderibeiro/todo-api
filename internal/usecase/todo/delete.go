package todo

import (
	"context"

	"todo-api/internal/domain/todo"
)

type Delete struct {
	Repo todo.Repository
}

func (u *Delete) Execute(ctx context.Context, id string) error {
	return u.Repo.Delete(ctx, id)
}
