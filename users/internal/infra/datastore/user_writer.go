package datastore

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/nhoainam/training-project/users/internal/domain/entity"
	"github.com/nhoainam/training-project/users/internal/domain/gateway"
	"github.com/nhoainam/training-project/users/internal/infra/query"
)

type userWriter struct{}

func NewUserWriter() gateway.UserCommandsGateway {
	return &userWriter{}
}

func (w *userWriter) Logout(ctx context.Context, userID int64) error {
	_, err := DBFromContext(ctx)
	if err != nil {
		return fmt.Errorf("get db from context: %w", err)
	}

	return nil
}

func (w *userWriter) Register(ctx context.Context, username, password string) (*entity.User, error) {
	db, err := DBFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("get db from context: %w", err)
	}

	q := query.Use(db).User
	qb := q.WithContext(ctx)

	if _, err := qb.Where(q.Username.Eq(username)).First(); err == nil {
		return nil, errors.New("username already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("query existing user: %w", err)
	}

	hashedPassword, err := hashPassword(password)
	if err != nil {
		return nil, err
	}

	newUser := &entity.User{
		Username: username,
		Password: hashedPassword,
	}

	if err := qb.Create(newUser); err != nil {
		return nil, fmt.Errorf("create new user: %w", err)
	}

	return &entity.User{
		ID:       newUser.ID,
		Username: newUser.Username,
	}, nil
}
