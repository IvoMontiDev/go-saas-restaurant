package main

import (
	"log"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ivomonti/go-saas-restaurant/internal/cache"
	"github.com/ivomonti/go-saas-restaurant/internal/config"
	"github.com/ivomonti/go-saas-restaurant/internal/database"
	"github.com/ivomonti/go-saas-restaurant/internal/handler"
	"github.com/ivomonti/go-saas-restaurant/internal/routes"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load(".env")

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config load failed: %v", err)
	}

	// Initialize TenantManager (admin DB connection + caching)
	tm := database.GetTenantManager()
	if err := tm.Initialize(cfg); err != nil {
		log.Fatalf("tenant manager init failed: %v", err)
	}
	defer tm.CloseAll()

	// Initialize MenuCache
	_ = cache.GetInstance()

	// Initialize Gin
	r := gin.Default()

	// Initialize handlers
	menuHandler := handler.NewMenuHandler()

	// Register routes
	routes.RegisterRoutes(r, menuHandler)

	// Start server
	addr := ":" + strconv.Itoa(cfg.Server.Port)
	log.Printf("✓ Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server start failed: %v", err)
	}
}
