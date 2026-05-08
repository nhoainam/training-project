package dataloader

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/graph-gophers/dataloader/v7"

	"github.com/nhoainam/training-project/todos-bff/internal/domain/gateway"
	"github.com/nhoainam/training-project/todos-bff/internal/handler/graph/model"
	"github.com/nhoainam/training-project/todos-bff/internal/handler/graph/scalar"
)

type Loaders struct {
	UserLoader     *dataloader.Loader[string, *model.User]
	TodoListLoader *dataloader.Loader[string, *model.TodoList]
}

type userBatchLoader struct {
	userServiceQueriesGateway gateway.UserServiceQueriesGateway
}

func (b *userBatchLoader) batchGetUsers(ctx context.Context, keys []string) []*dataloader.Result[*model.User] {
	results := make([]*dataloader.Result[*model.User], len(keys))
	var ids []int64
	keyToIdxs := make(map[string][]int)
	seen := make(map[int64]bool)

	for i, key := range keys {
		results[i] = &dataloader.Result[*model.User]{}
		keyToIdxs[key] = append(keyToIdxs[key], i)
		parts := strings.Split(key, "/")
		if len(parts) == 2 && parts[0] == "users" {
			if parsedID, err := strconv.ParseInt(parts[1], 10, 64); err == nil {
				if !seen[parsedID] {
					ids = append(ids, parsedID)
					seen[parsedID] = true
				}
			}
		}
	}

	if len(ids) > 0 {
		users, err := b.userServiceQueriesGateway.BatchGetUsers(ctx, ids)
		if err != nil {
			for i := range results {
				results[i].Error = err
			}
			return results
		}

		for _, u := range users {
			key := "users/" + strconv.FormatInt(u.ID.Int64(), 10)
			if idxs, ok := keyToIdxs[key]; ok {
				for _, idx := range idxs {
					results[idx].Data = &model.User{
						Username: u.Username,
						ID:       int(u.ID),
					}
				}
			}
		}
	}

	return results
}

type todoListBatchLoader struct{}

func (b *todoListBatchLoader) batchGetTodoLists(ctx context.Context, keys []string) []*dataloader.Result[*model.TodoList] {
	results := make([]*dataloader.Result[*model.TodoList], len(keys))
	for i, key := range keys {
		results[i] = &dataloader.Result[*model.TodoList]{
			Data: &model.TodoList{
				Name:  scalar.ResourceName(key),
				Title: key,
			},
			Error: nil,
		}
	}
	return results
}

func NewLoaders(userServiceQueriesGateway gateway.UserServiceQueriesGateway) *Loaders {
	userLoader := &userBatchLoader{
		userServiceQueriesGateway: userServiceQueriesGateway,
	}
	todoListLoader := &todoListBatchLoader{}

	return &Loaders{
		UserLoader: dataloader.NewBatchedLoader(
			userLoader.batchGetUsers,
			dataloader.WithCache[string, *model.User](&dataloader.NoCache[string, *model.User]{}),
			dataloader.WithWait[string, *model.User](time.Millisecond*5),
		),
		TodoListLoader: dataloader.NewBatchedLoader(
			todoListLoader.batchGetTodoLists,
			dataloader.WithCache[string, *model.TodoList](&dataloader.NoCache[string, *model.TodoList]{}),
			dataloader.WithWait[string, *model.TodoList](time.Millisecond*5),
		),
	}
}

type key string

const loadersKey key = "dataloaders"

func For(ctx context.Context) *Loaders {
	return ctx.Value(loadersKey).(*Loaders)
}

func WithLoaders(ctx context.Context, loaders *Loaders) context.Context {
	return context.WithValue(ctx, loadersKey, loaders)
}
