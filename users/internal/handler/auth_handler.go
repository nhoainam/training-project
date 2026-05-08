package handler

import (
	"github.com/go-playground/validator/v10"

	"github.com/nhoainam/training-project/users/internal/usecase"
	userv1 "github.com/nhoainam/training-project/users/proto/user/v1"
)

// auth_handler.go — gRPC server struct and constructor for the Users service.
// Each RPC method is implemented in its own file:
//   login_handler.go, logout_handler.go, register_handler.go,
//   get_user_handler.go, batch_get_users_handler.go

type server struct {
	userv1.UnimplementedUserServiceServer
	login     usecase.UserLogin
	logout    usecase.UserLogout
	register  usecase.UserRegister
	getter    usecase.UserGetter
	validator *validator.Validate
}

func NewServer(
	login usecase.UserLogin,
	logout usecase.UserLogout,
	register usecase.UserRegister,
	getter usecase.UserGetter,
	validator *validator.Validate,
) userv1.UserServiceServer {
	return &server{
		login:     login,
		logout:    logout,
		register:  register,
		getter:    getter,
		validator: validator,
	}
}
