package output

import "github.com/nhoainam/training-project/todos-bff/internal/domain/entity"

type LoginOutput struct {
	User        *entity.User
	AccessToken string
}

type LogoutOutput struct{}

type RegisterOutput struct {
	User *entity.User
}
