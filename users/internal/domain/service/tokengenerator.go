package service

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/nhoainam/training-project/users/internal/usecase"
)

type tokenGeneratorService struct {
	secret string
}

func NewTokenGeneratorService() (usecase.TokenGenerator, error) {
	secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if secret == "" {
		return nil, errors.New("JWT_SECRET must be set")
	}
	return &tokenGeneratorService{secret: secret}, nil
}

func (s *tokenGeneratorService) GenerateToken(userID int64, username string) (string, error) {
	if userID <= 0 {
		return "", errors.New("invalid user id")
	}
	if strings.TrimSpace(username) == "" {
		return "", errors.New("username is required")
	}

	if s.secret == "" {
		return "", errors.New("JWT_SECRET is not set")
	}

	now := time.Now().UTC()

	claims := jwt.MapClaims{
		"sub":      strconv.FormatInt(userID, 10),
		"user_id":  userID,
		"username": username,
		"iat":      now.Unix(),
		"exp":      now.Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(s.secret))
	if err != nil {
		return "", fmt.Errorf("sign jwt payload: %w", err)
	}

	return signedToken, nil
}
