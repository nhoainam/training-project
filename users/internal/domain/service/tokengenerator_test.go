package service

import (
	"os"
	"testing"
)

func TestTokenGeneratorService_GenerateToken(t *testing.T) {
	// Set the environment variable for testing
	originalSecret := os.Getenv("JWT_SECRET")
	t.Cleanup(func() {
		os.Setenv("JWT_SECRET", originalSecret)
	})

	os.Setenv("JWT_SECRET", "super-secret-key")

	sut, err := NewTokenGeneratorService()
	if err != nil {
		t.Fatalf("failed to init TokenGeneratorService: %v", err)
	}

	type args struct {
		userID   int64
		username string
	}

	type testcase struct {
		args    args
		wantErr bool
	}

	tests := map[string]testcase{
		"Success": {
			args: args{
				userID:   100,
				username: "testuser",
			},
			wantErr: false,
		},
		"Error: invalid user id": {
			args: args{
				userID:   0,
				username: "testuser",
			},
			wantErr: true,
		},
		"Error: username required": {
			args: args{
				userID:   100,
				username: "",
			},
			wantErr: true,
		},
	}

	for name, tt := range tests {
		tt := tt
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			token, err := sut.GenerateToken(tt.args.userID, tt.args.username)

			if (err != nil) != tt.wantErr {
				t.Errorf("TokenGeneratorService.GenerateToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && token == "" {
				t.Errorf("TokenGeneratorService.GenerateToken() returned empty token on success")
			}
		})
	}
}

func TestNewTokenGeneratorService(t *testing.T) {
	originalSecret := os.Getenv("JWT_SECRET")
	t.Cleanup(func() {
		os.Setenv("JWT_SECRET", originalSecret)
	})

	type args struct {
		secret string
	}

	type testcase struct {
		args    args
		wantErr bool
	}

	tests := map[string]testcase{
		"Success": {
			args: args{
				secret: "super-secret-key",
			},
			wantErr: false,
		},
		"Error: empty secret": {
			args: args{
				secret: "",
			},
			wantErr: true,
		},
	}

	for name, tt := range tests {
		tt := tt
		t.Run(name, func(t *testing.T) {
			// Do NOT use t.Parallel() here because it mutates global env vars!
			os.Setenv("JWT_SECRET", tt.args.secret)
			sut, err := NewTokenGeneratorService()

			if (err != nil) != tt.wantErr {
				t.Errorf("NewTokenGeneratorService() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && sut == nil {
				t.Errorf("NewTokenGeneratorService() returned nil sut on success")
			}
		})
	}
}
