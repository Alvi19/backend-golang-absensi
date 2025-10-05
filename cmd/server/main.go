package main

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/Alvi19/backend-golang-test/internal/config"
	"github.com/Alvi19/backend-golang-test/internal/delivery/middleware"
	"github.com/Alvi19/backend-golang-test/internal/delivery/router"
	"github.com/labstack/echo/v4"
	_ "github.com/lib/pq"
)

func main() {
	cfg, err := config.NewConfigFromEnv()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect DB
	db, err := sql.Open("postgres", cfg.PostgresDSN())
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Cannot reach DB: %v", err)
	}

	log.Println("✅ Database connected")

	// Init Echo
	e := echo.New()

	// Init Router
	router.NewRouter(e, cfg, db)

	// CORS Middleware
	middleware.CORS(e)

	// Jalankan server
	addr := fmt.Sprintf(":%s", cfg.AppPort)
	log.Printf("🚀 Server running on %s", addr)
	e.Logger.Fatal(e.Start(addr))
}
