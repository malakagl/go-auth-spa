package auth

import (
	"database/sql"
	"testing"

	"auth-server/internal/user"

	_ "github.com/mattn/go-sqlite3"
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}

	query := `
	CREATE TABLE users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`
	if _, err := db.Exec(query); err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	return db
}

func TestSignUp(t *testing.T) {
	db := setupTestDB(t)
	defer func() {
		if err := db.Close(); err != nil {
			t.Errorf("failed to close db: %v", err)
		}
	}()

	repo := user.NewRepository(db)
	service := NewService(repo, "test-secret")

	tests := []struct {
		name    string
		req     SignUpRequest
		wantErr bool
		errType error
	}{
		{
			name: "valid signup",
			req: SignUpRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			wantErr: false,
		},
		{
			name: "invalid email",
			req: SignUpRequest{
				Email:    "invalid-email",
				Password: "password123",
			},
			wantErr: true,
			errType: ErrInvalidEmail,
		},
		{
			name: "weak password",
			req: SignUpRequest{
				Email:    "test2@example.com",
				Password: "short",
			},
			wantErr: true,
			errType: ErrWeakPassword,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := service.SignUp(tt.req)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				if tt.errType != nil && err != tt.errType {
					t.Errorf("expected error %v, got %v", tt.errType, err)
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if resp.Email != tt.req.Email {
				t.Errorf("expected email %s, got %s", tt.req.Email, resp.Email)
			}
			if resp.Token == "" {
				t.Error("expected token, got empty string")
			}
		})
	}
}

func TestSignIn(t *testing.T) {
	db := setupTestDB(t)
	defer func() {
		if err := db.Close(); err != nil {
			t.Errorf("failed to close db: %v", err)
		}
	}()

	repo := user.NewRepository(db)
	service := NewService(repo, "test-secret")

	// Create test user
	signupReq := SignUpRequest{
		Email:    "test@example.com",
		Password: "password123",
	}
	_, err := service.SignUp(signupReq)
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	tests := []struct {
		name    string
		req     SignInRequest
		wantErr bool
	}{
		{
			name: "valid signin",
			req: SignInRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			wantErr: false,
		},
		{
			name: "wrong password",
			req: SignInRequest{
				Email:    "test@example.com",
				Password: "wrongpassword",
			},
			wantErr: true,
		},
		{
			name: "non-existent user",
			req: SignInRequest{
				Email:    "nonexistent@example.com",
				Password: "password123",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := service.SignIn(tt.req)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if resp.Token == "" {
				t.Error("expected token, got empty string")
			}
		})
	}
}

func TestValidateToken(t *testing.T) {
	db := setupTestDB(t)
	defer func() {
		if err := db.Close(); err != nil {
			t.Errorf("failed to close db: %v", err)
		}
	}()

	repo := user.NewRepository(db)
	service := NewService(repo, "test-secret")

	// Create user and get token
	resp, err := service.SignUp(SignUpRequest{
		Email:    "test@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	tests := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{
			name:    "valid token",
			token:   resp.Token,
			wantErr: false,
		},
		{
			name:    "invalid token",
			token:   "invalid.token.here",
			wantErr: true,
		},
		{
			name:    "empty token",
			token:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID, err := service.ValidateToken(tt.token)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if userID != resp.ID {
				t.Errorf("expected user ID %d, got %d", resp.ID, userID)
			}
		})
	}
}
