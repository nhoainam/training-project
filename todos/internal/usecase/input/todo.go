package input

import (
	"time"

	"github.com/nhoainam/training-project/todos/internal/domain/entity"
)

// todo.go — Use Case Input DTOs
//
// Phase 1: gRPC & Protobuf — UseCase Layer
//
// This file is responsible for:
// 1. Define input structs for each use case:
//    - TodoGetter  { TodoID domain.TodoID }
//    - TodoCreator { Title string, Content string, ListID domain.TodoListID, CreatorID domain.UserID }
//    - TodoUpdater { TodoID domain.TodoID, Title *string, Content *string, Status *domain.TodoStatus }
//    - TodoDeleter { TodoID domain.TodoID }
//    - TodoLister  { ListID domain.TodoListID, Status *domain.TodoStatus, Offset int, Limit int }
//
// Why input DTOs?
// - Decouple use case inputs from transport (proto) messages
// - The handler converts proto → input DTO
// - Use pointer fields for optional/partial updates (e.g., *string for Title in update)
//
// See: resources/phase-01-architecture-grpc.md (DTO pattern)
// See: resources/phase-01-architecture-grpc.md (input/output DTOs)

type TodoGetter struct {
	Name entity.TodoResourceName
}

type TodoCreator struct {
	Title     string `validate:"required"`
	Content   string `validate:"required"`
	DueDate   *time.Time
	ListID    entity.TodoListID `validate:"required"`
	CreatorID entity.UserID     `validate:"required"`
	Status    entity.TodoStatus `validate:"required"`
}

type TodoUpdater struct {
	Name    entity.TodoResourceName
	Title   *string            `validate:"omitempty"`
	Content *string            `validate:"omitempty"`
	Status  *entity.TodoStatus `validate:"omitempty"`
	DueDate *time.Time         `validate:"omitempty"`
}

type TodoDeleter struct {
	Name entity.TodoResourceName
}

type TodoLister struct {
	Name   entity.TodoListResourceName
	Status *entity.TodoStatus
	Limit  int32
	Offset int32
}
