package auth

import (
	"errors"
	"fmt"
	"regexp"
	"time"

	"auth-server/internal/user"

	jwt "github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	// ErrInvalidCredentials is returned when login fails due to incorrect email or password.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrInvalidEmail is returned when the email format is invalid.
	ErrInvalidEmail = errors.New("invalid email format")
	// ErrWeakPassword is returned when the password does not meet security requirements.
	ErrWeakPassword = errors.New("password must be at least 8 characters")
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// Service handles authentication logic.
type Service struct {
	userRepo  *user.Repository
	jwtSecret []byte
}

// NewService creates a new instance of Service.
func NewService(userRepo *user.Repository, jwtSecret string) *Service {
	return &Service{
		userRepo:  userRepo,
		jwtSecret: []byte(jwtSecret),
	}
}

// SignUpRequest contains the data required for user registration.
type SignUpRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// SignInRequest contains the data required for user login.
type SignInRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse contains the authentication response data.
type AuthResponse struct {
	ID    int    `json:"id"`
	Email string `json:"email"`
	Token string `json:"token"`
}

// UserResponse contains the user profile data.
type UserResponse struct {
	ID    int    `json:"id"`
	Email string `json:"email"`
}

// SignUp registers a new user.
func (s *Service) SignUp(req SignUpRequest) (*AuthResponse, error) {
	// Validate input
	if err := s.validateEmail(req.Email); err != nil {
		return nil, err
	}
	if err := s.validatePassword(req.Password); err != nil {
		return nil, err
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hashing password: %w", err)
	}

	// Create user
	u, err := s.userRepo.Create(user.CreateUserDTO{
		Email:    req.Email,
		Password: string(hashedPassword),
	})
	if err != nil {
		return nil, err
	}

	// Generate token
	token, err := s.generateToken(u.ID)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		ID:    u.ID,
		Email: u.Email,
		Token: token,
	}, nil
}

// SignIn authenticates a user.
func (s *Service) SignIn(req SignInRequest) (*AuthResponse, error) {
	// Get user by email
	u, err := s.userRepo.GetByEmail(req.Email)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	// Compare password
	if err = bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	// Generate token
	token, err := s.generateToken(u.ID)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		ID:    u.ID,
		Email: u.Email,
		Token: token,
	}, nil
}

// GetUserByID retrieves a user by their ID.
func (s *Service) GetUserByID(id int) (*UserResponse, error) {
	u, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	return &UserResponse{
		ID:    u.ID,
		Email: u.Email,
	}, nil
}

// ValidateToken validates the JWT token and returns the user ID.
func (s *Service) ValidateToken(tokenString string) (int, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.jwtSecret, nil
	})

	if err != nil {
		return 0, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		userID, ok := claims["user_id"].(float64)
		if !ok {
			return 0, errors.New("invalid token claims")
		}
		return int(userID), nil
	}

	return 0, errors.New("invalid token")
}

func (s *Service) generateToken(userID int) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

func (s *Service) validateEmail(email string) error {
	if !emailRegex.MatchString(email) {
		return ErrInvalidEmail
	}
	return nil
}

func (s *Service) validatePassword(password string) error {
	if len(password) < 8 {
		return ErrWeakPassword
	}
	return nil
}
