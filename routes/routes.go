package routes

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"school-management-system/controllers"
	"school-management-system/middleware"
)

func SetupRoutes() *mux.Router {
	router := mux.NewRouter()

	// Global middleware
	router.Use(corsMiddleware)
	router.Use(loggingMiddleware)

	// Public routes
	router.HandleFunc("/api/health", healthCheck).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/login", controllers.Login).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/register", controllers.Register).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/students", controllers.GetAllStudents).Methods("GET", "OPTIONS")

	// Authenticated routes
	router.Handle("/api/students/{id:[0-9]+}",
		middleware.AuthMiddleware(http.HandlerFunc(controllers.GetStudent)),
	).Methods("GET", "OPTIONS")

	// Admin-only routes
	router.Handle("/api/students",
		middleware.AuthMiddleware(middleware.AdminOnly(http.HandlerFunc(controllers.CreateStudent))),
	).Methods("POST", "OPTIONS")

	router.Handle("/api/students/{id:[0-9]+}",
		middleware.AuthMiddleware(middleware.AdminOnly(http.HandlerFunc(controllers.UpdateStudent))),
	).Methods("PUT", "OPTIONS")

	router.Handle("/api/students/{id:[0-9]+}",
		middleware.AuthMiddleware(middleware.AdminOnly(http.HandlerFunc(controllers.DeleteStudent))),
	).Methods("DELETE", "OPTIONS")

	// User management (Admin only)
	router.Handle("/api/users",
		middleware.AuthMiddleware(middleware.AdminOnly(http.HandlerFunc(controllers.GetAllUsers))),
	).Methods("GET", "OPTIONS")

	router.Handle("/api/users",
		middleware.AuthMiddleware(middleware.AdminOnly(http.HandlerFunc(controllers.CreateUser))),
	).Methods("POST", "OPTIONS")

	router.Handle("/api/users/{id:[0-9]+}",
		middleware.AuthMiddleware(middleware.AdminOnly(http.HandlerFunc(controllers.DeleteUser))),
	).Methods("DELETE", "OPTIONS")

	return router
}

// Middleware for CORS
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = "*"
		}

		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, Accept")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Max-Age", "3600")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Middleware for logging requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] %s", r.Method, r.RequestURI)
		next.ServeHTTP(w, r)
	})
}

// Health check endpoint
func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok","message":"School Management System API is running"}`))
}
