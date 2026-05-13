package grpc_client

import (
	"context"

	"github.com/nhoainam/training-project/todos-bff/internal/apperrors"
	"github.com/nhoainam/training-project/todos-bff/internal/domain/entity"
	"github.com/nhoainam/training-project/todos-bff/internal/domain/gateway"
	"github.com/nhoainam/training-project/todos-bff/internal/infra/grpc_client/mapper"
	todopb "github.com/nhoainam/training-project/todos/proto/todo/v1"
)

type TodoQueriesClient struct {
	client todopb.TodosServiceClient
}

func NewTodoQueriesClient(client todopb.TodosServiceClient) gateway.TodoServiceQueriesGateway {
	return &TodoQueriesClient{client: client}
}

func (c *TodoQueriesClient) GetTodo(ctx context.Context, userID, listID, todoID int64) (*entity.Todo, error) {
	name := entity.TodoResourceName{
		UserID:     entity.UserID(userID),
		TodoListID: entity.TodoListID(listID),
		TodoID:     entity.TodoID(todoID),
	}.String()

	resp, err := c.client.GetTodo(ctx, &todopb.GetTodoRequest{Name: name})
	if err != nil {
		return nil, apperrors.GrpcStatusToAppError(err)
	}
	return mapper.TodoFromProto(resp.Todo), nil
}

func (c *TodoQueriesClient) ListTodos(ctx context.Context, userID, listID int64, opts *gateway.ListTodosOptions) (*gateway.OffsetPageResult[*entity.Todo], error) {
	parent := entity.TodoListResourceName{
		UserID:     entity.UserID(userID),
		TodoListID: entity.TodoListID(listID),
	}.String()

	limit := int32(20)
	offset := int32(0)
	if opts != nil && opts.Pagination != nil {
		limit = int32(opts.Pagination.Limit)
		offset = int32(opts.Pagination.Offset)
	}

	resp, err := c.client.ListTodos(ctx, &todopb.ListTodosRequest{Parent: parent, Limit: limit, Offset: offset})
	if err != nil {
		return nil, apperrors.GrpcStatusToAppError(err)
	}
	return &gateway.OffsetPageResult[*entity.Todo]{
		Items:      mapper.ListTodosFromProto(resp),
		TotalCount: int64(resp.GetTotalCount()),
		ListName:   resp.GetListName(),
		Page: &gateway.OffsetPage{
			Offset: int(offset),
			Limit:  int(limit),
		},
	}, nil
}
