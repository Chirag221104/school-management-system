package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"github.com/rs/cors"


	"school-management-system/config"
	"school-management-system/database"
	"school-management-system/routes"
)

func main() {
	// Print banner
	printBanner()

	// Load configuration
	log.Println("Loading configuration...")
	config.LoadConfig()

	// Initialize database
	log.Println("Connecting to database...")
	if err := database.InitDatabase(); err != nil {
		log.Fatal("❌ Failed to initialize database:", err)
	}
	defer database.CloseDatabase()

	// Setup routes
	log.Println("Setting up routes...")
	
	router := routes.SetupRoutes()

	// Wrap router with CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"}, // allow all origins (or set your frontend URL)
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
	})

	handler := c.Handler(router)

	// Configure server
	server := &http.Server{
		Addr:         ":" + config.AppConfig.ServerPort,
		Handler:      handler, // <-- use CORS-wrapped handler
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}


	// Start server in a goroutine
	go func() {
		log.Printf("✓ Server starting on port %s...", config.AppConfig.ServerPort)
		log.Printf("✓ Environment: %s", config.AppConfig.Environment)
		log.Printf("✓ API Base URL: http://localhost:%s/api", config.AppConfig.ServerPort)
		
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("❌ Server failed to start:", err)
		}
	}()

	// Print available endpoints
	printEndpoints(config.AppConfig.ServerPort)

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("\n⚠️  Server shutting down gracefully...")
	log.Println("✓ Shutdown complete. Goodbye!")
}

func printBanner() {
	banner := `
╔═══════════════════════════════════════════════════════════╗
║                                                           ║
║     School Management System API with RBAC                ║
║     Version 1.0.0                                         ║
║                                                           ║
╚═══════════════════════════════════════════════════════════╝
`
	fmt.Println(banner)
}

func printEndpoints(port string) {
	baseURL := fmt.Sprintf("http://localhost:%s/api", port)
	
	fmt.Println("\n📋 Available API Endpoints:")
	fmt.Println("════════════════════════════════════════════════════════")
	fmt.Println("\n🔓 Public Endpoints:")
	fmt.Printf("  POST   %s/login          - User login\n", baseURL)
	fmt.Printf("  POST   %s/register       - User registration\n", baseURL)
	fmt.Printf("  GET    %s/health         - API health check\n", baseURL)
	
	fmt.Println("\n🔒 Protected Endpoints (Requires Authentication):")
	fmt.Printf("  GET    %s/students       - Get all students (Admin & Student)\n", baseURL)
	fmt.Printf("  GET    %s/students/:id   - Get student by ID (Admin & Student)\n", baseURL)
	
	fmt.Println("\n👑 Admin Only Endpoints:")
	fmt.Printf("  POST   %s/students       - Create new student\n", baseURL)
	fmt.Printf("  PUT    %s/students/:id   - Update student\n", baseURL)
	fmt.Printf("  DELETE %s/students/:id   - Delete student\n", baseURL)
	
	fmt.Println("\n════════════════════════════════════════════════════════")
	fmt.Println("\n✨ Server is ready to accept requests!")
	fmt.Println("Press Ctrl+C to stop the server\n")
}
