package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/vivek863/go-rate-limiter/internal/config"
	"github.com/vivek863/go-rate-limiter/internal/middleware"
	"github.com/vivek863/go-rate-limiter/internal/redis"
)

func main() {
	// 1. Load Config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Config Error: %v", err)
	}

	// 2. Init Redis
	rc, err := redis.NewRedisClient(cfg)
	if err != nil {
		log.Fatalf("Redis Error: %v", err)
	}
	fmt.Println("Connected to Redis successfully!")

	// 3. Define your Router (Mux)
	mux := http.NewServeMux()

	// 4. Define an actual API endpoint
	mux.HandleFunc("/api/resource", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"message": "Access Granted", "status": "success"}`)
	})

	// 5. Wrap the mux with the RateLimiter Middleware
	// This ensures every request to '/api/resource' is checked against Redis
	protectedHandler := middleware.RateLimiter(rc, cfg)(mux)

	// 6. Start the HTTP Server
	serverAddr := fmt.Sprintf(":%d", cfg.Server.Port)
	fmt.Printf("Rate Limiter Service is running on %s...\n", serverAddr)

	if err := http.ListenAndServe(serverAddr, protectedHandler); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
