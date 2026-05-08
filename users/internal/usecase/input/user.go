package input

type LoginInput struct {
	Username string
	Password string
}

type LogoutInput struct {
	UserID int64
}

type RegisterInput struct {
	Username string `validate:"required,min=3,max=32,alphanum"`
	Password string `validate:"required,min=6"`
}

type BatchGetUsersInput struct {
	IDs []int64
}
