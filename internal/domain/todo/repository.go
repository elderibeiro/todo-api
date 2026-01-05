package todo

import "context"

type Repository interface {
	Save(ctx context.Context, t *Todo) error
	Get(ctx context.Context, id string) (*Todo, error)
	List(ctx context.Context) ([]*Todo, error)
	Update(ctx context.Context, t *Todo) error
	Delete(ctx context.Context, id string) error
}
