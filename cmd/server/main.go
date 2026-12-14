package main

import (
	"context"
	"errors"
	"llm-gateway/api"
	"llm-gateway/config"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func Health(c *gin.Context) {

	c.JSON(http.StatusOK, gin.H{"status": "ok"})

}

func main() {
	// 1. Configure the standard HTTP server

	err := godotenv.Load()
	if err != nil {
		slog.Error("failed to load env file", "error", err)
		os.Exit(1)

	}
	PORT := os.Getenv("PORT")
	DSN := os.Getenv("DB_URL")

	dbctx, dbcancel := context.WithTimeout(context.Background(), 10*time.Second)
	db, err := config.ConnectTODB(dbctx, DSN)
	dbcancel()
	if err != nil {
		slog.Error("failed to connect to db", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	handler := api.NewHandler(db)

	if PORT == "" {
		//if port is missing fallback to 8080 port
		PORT = "8080"
	}

	r := gin.Default()
	r.GET("/health", Health)
	r.POST("/v1/tenants", handler.InsertIntoTenants)
	r.POST("/v1/auth/register",handler.)

	server := &http.Server{
		Addr:    ":" + PORT,
		Handler: r,
	}

	// 2. Start the server in a background goroutine so it doesn't block main
	go func() {
		slog.Info("starting server", "port", PORT)

		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			// log.Fatalf("Server forced to shutdown: %v", err)
			slog.Error("server forced to shutdown", "error", err)
			os.Exit(1)

		}
	}()

	// 3. Create a channel to listen for OS signals
	// A buffered channel is recommended to ensure signals aren't missed
	quit := make(chan os.Signal, 1)

	// Notify this channel on Ctrl+C (SIGINT) or Kubernetes/Docker stop (SIGTERM)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Block the main goroutine until a signal is received

	<-quit
	slog.Info("shutting down server...")
	// 4. Create a context with a timeout for the shutdown process
	// This forces the server to close after 10 seconds even if requests are hanging
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 5. Clean up other resources concurrently if needed (e.g., databases)
	// Example: defer db.Close()

	// 6. Trigger the graceful shutdown
	// This stops accepting new connections and waits for active ones to finish

	if err := server.Shutdown(ctx); err != nil {
		slog.Info("shutdown error", "error", err)
	}
	slog.Info("server exited successfully")
}
