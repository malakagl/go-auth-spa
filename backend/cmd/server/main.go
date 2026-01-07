package main

import (
	"auth-server/internal/auth"
	"auth-server/internal/config"
	"auth-server/internal/database"
	"auth-server/internal/user"
	"log"
	"net/http"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.New(cfg.DBPath)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize repositories
	userRepo := user.NewRepository(db)

	// Initialize services
	authService := auth.NewService(userRepo, cfg.JWTSecret)

	// Initialize handlers
	authHandler := auth.NewHandler(authService)

	// Setup routes
	mux := http.NewServeMux()

	mux.HandleFunc("/api/auth/signup", allowMethod(http.MethodPost, authHandler.SignUp))
	mux.HandleFunc("/api/auth/signin", allowMethod(http.MethodPost, authHandler.SignIn))
	mux.HandleFunc("/api/auth/signout", allowMethod(http.MethodPost, authHandler.SignOut))
	mux.HandleFunc("/api/me", allowMethod(http.MethodGet, auth.RequireAuth(authService, authHandler.Me)))

	// Add health check
	mux.HandleFunc("/health", allowMethod(http.MethodGet, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy"}`))
	}))

	// Start server
	addr := "0.0.0.0:" + cfg.Port
	log.Printf("Server starting on %s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func allowMethod(method string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		next(w, r)
	}
}
