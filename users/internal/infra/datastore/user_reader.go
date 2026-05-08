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

type userReader struct{}

func NewUserReader() gateway.UserQueriesGateway {
	return &userReader{}
}

func (r *userReader) Login(ctx context.Context, username, password string) (*entity.User, error) {
	db, err := DBFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("get db from context: %w", err)
	}

	q := query.Use(db).User
	qb := q.WithContext(ctx)

	user, err := qb.Where(q.Username.Eq(username)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid username or password")
		}
		return nil, fmt.Errorf("query user by username: %w", err)
	}

	if !verifyPassword(password, user.Password) {
		return nil, errors.New("invalid username or password")
	}

	return &entity.User{
		ID:       entity.UserID(user.ID),
		Username: user.Username,
	}, nil
}

func (r *userReader) BatchGetUsers(ctx context.Context, ids []int64) ([]*entity.User, error) {
	db, err := DBFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("get db from context: %w", err)
	}

	q := query.Use(db).User
	qb := q.WithContext(ctx)

	users, err := qb.Where(q.ID.In(ids...)).Find()
	if err != nil {
		return nil, fmt.Errorf("query users by ids: %w", err)
	}

	// We need to return exactly the same length and order, but dataloader does order mapping.
	// Actually, the gateway just needs to return found users.
	result := make([]*entity.User, len(users))
	for i, u := range users {
		result[i] = &entity.User{
			ID:       entity.UserID(u.ID),
			Username: u.Username,
		}
	}
	return result, nil
}
