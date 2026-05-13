package entity

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// todo_list.go — TodoList Entity & Strong Types
//
// Phase 1: Clean Architecture — Domain Layer
//
// This file is responsible for:
// 1. Define TodoListID as a strong type
// 2. Define the TodoList entity struct with fields:
//    - ID        TodoListID
//    - Name      string
//    - OwnerID   UserID
//    - CreatedAt time.Time
//    - UpdatedAt time.Time
//
// A TodoList groups multiple Todos together.
// Resource name format: users/{user_id}/todo-lists/{list_id}
//
// See: resources/phase-01-architecture-grpc.md (entity design)
// See: resources/phase-01-architecture-grpc.md (resource names)

type TodoListID int64

func (id TodoListID) Int64() int64 { return int64(id) }

type TodoList struct {
	ID        TodoListID
	Name      string
	OwnerID   UserID
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (l *TodoList) ResourceName() string {
	return TodoListResourceName{
		UserID:     l.OwnerID,
		TodoListID: l.ID,
	}.String()
}

type TodoListResourceName struct {
	UserID     UserID
	TodoListID TodoListID
}

func (n TodoListResourceName) String() string {
	return fmt.Sprintf("users/%d/todo-lists/%d", n.UserID, n.TodoListID)
}

func ParseTodoListResourceName(name string) (*TodoListResourceName, error) {
	// Parse "users/100/todo-lists/200" -> TodoListResourceName{...}
	parts := strings.Split(name, "/")
	if len(parts) != 4 {
		return nil, fmt.Errorf("invalid todo list resource name format")
	}

	if parts[0] != "users" || parts[2] != "todo-lists" {
		return nil, fmt.Errorf("invalid todo list resource name: %q", name)
	}

	userIDStr := parts[1]
	todoListIDStr := parts[3]

	if userIDStr == "" || todoListIDStr == "" {
		return nil, fmt.Errorf("invalid todo list resource name: %q, ids must not be empty", name)
	}

	uid, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid user id: %w", err)
	}
	if uid <= 0 {
		return nil, fmt.Errorf("invalid user id: must be > 0")
	}

	listID, err := strconv.ParseInt(todoListIDStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid todo list id: %w", err)
	}
	if listID <= 0 {
		return nil, fmt.Errorf("invalid todo list id: must be > 0")
	}

	return &TodoListResourceName{
		UserID:     UserID(uid),
		TodoListID: TodoListID(listID),
	}, nil
}
