package grpc_client

import (
	"context"

	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/nhoainam/training-project/todos-bff/internal/apperrors"
	"github.com/nhoainam/training-project/todos-bff/internal/domain/entity"
	"github.com/nhoainam/training-project/todos-bff/internal/domain/gateway"
	"github.com/nhoainam/training-project/todos-bff/internal/infra/grpc_client/mapper"
	todopb "github.com/nhoainam/training-project/todos/proto/todo/v1"
)

type TodoCommandsClient struct {
	client todopb.TodosServiceClient
}

func NewTodoCommandsClient(client todopb.TodosServiceClient) gateway.TodoServiceCommandsGateway {
	return &TodoCommandsClient{client: client}
}

func (c *TodoCommandsClient) UpdateTodo(ctx context.Context, userID, listID, todoID int64, input *gateway.UpdateTodoInput) (*entity.Todo, error) {
	name := entity.TodoResourceName{
		UserID:     entity.UserID(userID),
		TodoListID: entity.TodoListID(listID),
		TodoID:     entity.TodoID(todoID),
	}.String()

	todo := &todopb.Todo{Name: name}
	var updateMask []string
	if input.Title != nil {
		todo.Title = *input.Title
		updateMask = append(updateMask, "title")
	}
	if input.Content != nil {
		todo.Content = *input.Content
		updateMask = append(updateMask, "content")
	}
	if input.Status != nil {
		todo.Status = mapper.TodoStatusToProto(*input.Status)
		updateMask = append(updateMask, "status")
	}
	if input.DueDate != nil {
		todo.DueDate = timestamppb.New(*input.DueDate)
		updateMask = append(updateMask, "due_date")
	}
	req := &todopb.UpdateTodoRequest{
		Todo:       todo,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: updateMask},
	}
	resp, err := c.client.UpdateTodo(ctx, req)
	if err != nil {
		return nil, apperrors.GrpcStatusToAppError(err)
	}
	return mapper.TodoFromProto(resp.Todo), nil
}

func (c *TodoCommandsClient) CreateTodo(ctx context.Context, userID, listID int64, input *gateway.CreateTodoInput) (*entity.Todo, error) {
	if input == nil {
		return nil, apperrors.NewInvalidParameter("input cannot be nil", nil)
	}
	if input.Title == "" {
		return nil, apperrors.NewInvalidParameter("title is required", nil)
	}

	parent := entity.TodoListResourceName{
		UserID:     entity.UserID(userID),
		TodoListID: entity.TodoListID(listID),
	}.String()

	todo := &todopb.Todo{
		Title:   input.Title,
		Content: input.Content,
		Status:  mapper.TodoStatusToProto(input.Status),
	}
	if input.DueDate != nil {
		todo.DueDate = timestamppb.New(*input.DueDate)
	}

	req := &todopb.CreateTodoRequest{
		Parent: parent,
		Todo:   todo,
	}

	resp, err := c.client.CreateTodo(ctx, req)
	if err != nil {
		return nil, apperrors.GrpcStatusToAppError(err)
	}
	return mapper.TodoFromProto(resp.Todo), nil
}

func (c *TodoCommandsClient) DeleteTodo(ctx context.Context, userID, listID, todoID int64) error {
	name := entity.TodoResourceName{
		UserID:     entity.UserID(userID),
		TodoListID: entity.TodoListID(listID),
		TodoID:     entity.TodoID(todoID),
	}.String()

	_, err := c.client.DeleteTodo(ctx, &todopb.DeleteTodoRequest{Name: name})
	if err != nil {
		return apperrors.GrpcStatusToAppError(err)
	}
	return nil
}
