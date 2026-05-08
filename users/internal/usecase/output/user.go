package output

type LoginOutput struct {
	UserID      int64
	Username    string
	AccessToken string
}

type LogoutOutput struct{}

type RegisterOutput struct {
	UserID   int64
	Username string
}

type UserOutput struct {
	ID       int64
	Username string
}

type BatchGetUsersOutput struct {
	Users []*UserOutput
}
