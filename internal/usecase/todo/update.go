package todo

import (
	"context"

	"todo-api/internal/domain/todo"
)

type Update struct {
	Repo todo.Repository
}

func (u *Update) Execute(ctx context.Context, id string, title string, markDone bool) (*todo.Todo, error) {
	t, err := u.Repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	if title != "" {
		t.Title = title
	}

	if markDone {
		if err := t.Complete(); err != nil {
			return nil, err
		}
	}

	if err := u.Repo.Update(ctx, t); err != nil {
		return nil, err
	}

	return t, nil
}
