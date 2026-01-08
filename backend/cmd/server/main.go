package main

import (
	"errors"
	"log"
	"net/http"
	"time"

	"auth-server/internal/auth"
	"auth-server/internal/config"
	"auth-server/internal/database"
	"auth-server/internal/user"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.New(cfg.DBPath)
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("Failed to close database: %v", err)
		}
	}()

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
		if _, err := w.Write([]byte(`{"status":"healthy"}`)); err != nil {
			log.Printf("failed to write health check response: %v", err)
		}
	}))

	// Start server
	addr := "0.0.0.0:" + cfg.Port
	log.Printf("Server starting on %s", addr)

	server := &http.Server{
		Addr:              addr,
		Handler:           enableCORS(mux, cfg.AllowedOrigins),
		ReadHeaderTimeout: 3 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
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

func enableCORS(next http.Handler, allowedOrigins []string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		allowed := false

		// Check if the origin is allowed
		for _, o := range allowedOrigins {
			if o == "*" {
				allowed = true
				w.Header().Set("Access-Control-Allow-Origin", "*")
				break
			}
			if o == origin {
				allowed = true
				w.Header().Set("Access-Control-Allow-Origin", origin)
				break
			}
		}

		// If origin is not allowed and it's not a wildcard, we don't set the header
		// which effectively blocks the request in the browser
		if allowed {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
