package todo

import (
	"context"

	"todo-api/internal/domain/todo"
)

type Create struct {
	Repo todo.Repository
}

func (u *Create) Execute(ctx context.Context, title string) (*todo.Todo, error) {
	t, err := todo.New(title)
	if err != nil {
		return nil, err
	}

	if err := u.Repo.Save(ctx, t); err != nil {
		return nil, err
	}

	return t, nil
}
