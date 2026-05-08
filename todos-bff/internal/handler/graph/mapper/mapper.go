package mapper

import (
	"github.com/nhoainam/training-project/todos-bff/internal/apperrors"
	"github.com/nhoainam/training-project/todos-bff/internal/domain/entity"
	"github.com/nhoainam/training-project/todos-bff/internal/handler/graph/model"
	"github.com/nhoainam/training-project/todos-bff/internal/handler/graph/scalar"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/output"
)

func TodoFromOutput(out *output.TodoOutput) *model.Todo {
	if out == nil || out.Todo == nil {
		return nil
	}
	return &model.Todo{
		Name:      scalar.ResourceName(out.Todo.ResourceName()),
		Title:     out.Todo.Title,
		Content:   out.Todo.Content,
		Status:    toGraphQLStatus(out.Todo.Status),
		DueDate:   (*scalar.Time)(out.Todo.DueDate),
		CreatedAt: scalar.Time(out.Todo.CreatedAt),
	}
}

func toGraphQLStatus(s entity.TodoStatus) model.TodoStatus {
	switch s {
	case entity.TodoStatusPENDING:
		return model.TodoStatusTodoStatusTodo
	case entity.TodoStatusIN_PROGRESS:
		return model.TodoStatusTodoStatusInProgress
	case entity.TodoStatusDONE:
		return model.TodoStatusTodoStatusDone
	default:
		return model.TodoStatusTodoStatusUnspecified
	}
}

func TodoConnectionFromOutput(out *output.TodoListOutput) *model.TodoConnection {
	if out == nil || len(out.Todos) == 0 {
		return &model.TodoConnection{
			Edges:      []*model.TodoEdge{},
			PageInfo:   &model.PageInfo{HasNextPage: false},
			TotalCount: 0,
		}
	}

	edges := make([]*model.TodoEdge, len(out.Todos))
	for i, todo := range out.Todos {
		edges[i] = &model.TodoEdge{
			Node: TodoFromOutput(&output.TodoOutput{Todo: todo}),
		}
	}

	return &model.TodoConnection{
		Edges:      edges,
		PageInfo:   &model.PageInfo{HasNextPage: false},
		ListName:   out.ListName,
		TotalCount: out.TotalCount,
	}
}

func ToDomainTodoStatus(status *model.TodoStatus) (*entity.TodoStatus, error) {
	if status == nil {
		return nil, nil
	}

	var out entity.TodoStatus
	switch *status {
	case model.TodoStatusTodoStatusUnspecified, model.TodoStatusTodoStatusTodo:
		out = entity.TodoStatusPENDING
	case model.TodoStatusTodoStatusInProgress:
		out = entity.TodoStatusIN_PROGRESS
	case model.TodoStatusTodoStatusDone:
		out = entity.TodoStatusDONE
	default:
		return nil, apperrors.NewInvalidParameter("invalid todo status", nil)
	}

	return &out, nil
}
