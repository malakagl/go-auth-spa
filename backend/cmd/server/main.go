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

	if err := http.ListenAndServe(addr, enableCORS(mux, cfg.AllowedOrigins)); err != nil {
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
