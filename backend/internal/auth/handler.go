package auth

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"auth-server/internal/user"
)

// Handler manages authentication HTTP requests.
type Handler struct {
	service *Service
}

// NewHandler creates a new instance of Handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// ErrorResponse represents a JSON error response.
type ErrorResponse struct {
	Error string `json:"error"`
}

// SignUp handles user registration.
func (h *Handler) SignUp(w http.ResponseWriter, r *http.Request) {
	var req SignUpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.service.SignUp(req)
	if err != nil {
		switch {
		case errors.Is(err, user.ErrUserAlreadyExists):
			respondError(w, http.StatusConflict, "email already registered")
		case errors.Is(err, ErrInvalidEmail):
			respondError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, ErrWeakPassword):
			respondError(w, http.StatusBadRequest, err.Error())
		default:
			log.Printf("SignUp error: %v", err)
			respondError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	respondJSON(w, http.StatusCreated, resp)
}

// SignIn handles user login.
func (h *Handler) SignIn(w http.ResponseWriter, r *http.Request) {
	var req SignInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.service.SignIn(req)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			respondError(w, http.StatusUnauthorized, "invalid credentials")
		default:
			log.Printf("SignIn error: %v", err)
			respondError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	respondJSON(w, http.StatusOK, resp)
}

// Me returns the currently authenticated user's information.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int)

	resp, err := h.service.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			respondError(w, http.StatusNotFound, "user not found")
			return
		}
		log.Printf("Me error: %v", err)
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, resp)
}

// SignOut handles user logout.
func (h *Handler) SignOut(w http.ResponseWriter, r *http.Request) {
	// In a stateless JWT implementation, signout is handled client-side
	// by removing the token. This endpoint exists for API completeness.
	respondJSON(w, http.StatusOK, map[string]string{
		"message": "signed out successfully",
	})
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("failed to encode response: %v", err)
	}
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, ErrorResponse{Error: message})
}
