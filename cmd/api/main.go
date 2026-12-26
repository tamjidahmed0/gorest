package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"github.com/tamjidahmed0/gorest/internal/config"
	"github.com/tamjidahmed0/gorest/internal/db"
	"github.com/tamjidahmed0/gorest/internal/handler"
)

func main() {
	//Load the env
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config load failed: %v", err)
	}

	//load the postgress Db
	db, err := db.Connect(cfg.DatabaseURL)

	if err != nil {
		log.Fatalf("main db connect %v", err)
	}

	fmt.Println("Database connected.")

	//struct
	h := &handler.Handler{
		DB: db,
		Hub: handler.NewHub(),
	}

	//Register routes
	routes := handler.RegisterRoutes(h)

	//server configuration
	srv := &http.Server{
		Addr:         ":4000",
		Handler:      routes,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	//goroutines
	go func() {
		log.Println("Server listening on http://localhost:4000")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server error: %v", err)
		}

	}()

	//Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Forced shutdown: %v", err)
	}
	log.Println("Server exited cleanly")

}
