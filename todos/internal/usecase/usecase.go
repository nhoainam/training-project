package usecase

//go:generate go run go.uber.org/mock/mockgen@latest -destination=mock/usecase_mock.go -package=mock -source=usecase.go

import (
	"context"

	"github.com/nhoainam/training-project/todos/internal/usecase/input"
	"github.com/nhoainam/training-project/todos/internal/usecase/output"
)

type TodoGetter interface {
	Get(ctx context.Context, in *input.TodoGetter) (*output.TodoGetter, error)
}
type TodoCreator interface {
	Create(ctx context.Context, input *input.TodoCreator) (*output.TodoCreator, error)
}
type TodoUpdater interface {
	Update(ctx context.Context, in *input.TodoUpdater) (*output.TodoUpdater, error)
}
type TodoLister interface {
	List(ctx context.Context, in *input.TodoLister) (*output.TodoLister, error)
}
type TodoDeleter interface {
	Delete(ctx context.Context, in *input.TodoDeleter) error
}
