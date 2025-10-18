package routes

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"school-management-system/controllers"
	"school-management-system/middleware"
)

// SetupRoutes configures all application routes
// SetupRoutes configures all application routes
func SetupRoutes() *mux.Router {
	router := mux.NewRouter()

	// Add CORS middleware to all routes
	router.Use(corsMiddleware)
	router.Use(loggingMiddleware)

	// Health check endpoint
	router.HandleFunc("/api/health", healthCheck).Methods("GET", "OPTIONS")

	// Public routes (no authentication required)
	router.HandleFunc("/api/login", controllers.Login).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/register", controllers.Register).Methods("POST", "OPTIONS")
	
	// PUBLIC: Get all students (no auth required)
	router.HandleFunc("/api/students", controllers.GetAllStudents).Methods("GET", "OPTIONS")

	// Protected routes (authentication required)
	api := router.PathPrefix("/api").Subrouter()
	api.Use(middleware.AuthMiddleware)

	// Individual student operations require auth
	api.HandleFunc("/students/{id:[0-9]+}", controllers.GetStudent).Methods("GET", "OPTIONS")

	// Admin-only routes
	adminRouter := api.PathPrefix("/students").Subrouter()
	adminRouter.Use(middleware.AdminOnly)
	adminRouter.HandleFunc("", controllers.CreateStudent).Methods("POST", "OPTIONS")
	adminRouter.HandleFunc("/{id:[0-9]+}", controllers.UpdateStudent).Methods("PUT", "OPTIONS")
	adminRouter.HandleFunc("/{id:[0-9]+}", controllers.DeleteStudent).Methods("DELETE", "OPTIONS")

	return router
}

// corsMiddleware handles CORS - CRITICAL FOR BROWSER REQUESTS
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Allow requests from any origin (for development)
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = "*"
		}

		// Set CORS headers BEFORE any other processing
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, Accept")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Max-Age", "3600")

		// Handle preflight OPTIONS requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Continue to next handler
		next.ServeHTTP(w, r)
	})
}

// loggingMiddleware logs all requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Log requests (optional - uncomment if needed)
		log.Printf("[%s] %s %s from %s", r.Method, r.RequestURI, r.Proto, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}

// healthCheck endpoint for checking API status
func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok","message":"School Management System API is running"}`))
}
