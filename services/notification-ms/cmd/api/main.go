// Package main is the entry point for the notification microservice.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/maikel.angueira/go-ms/services/notification-ms/adapter/driven/config"
	"github.com/maikel.angueira/go-ms/services/notification-ms/adapter/driven/database"
	"github.com/maikel.angueira/go-ms/services/notification-ms/adapter/driven/persistence/model"
	"github.com/maikel.angueira/go-ms/services/notification-ms/adapter/driven/persistence/repository"
	appHttp "github.com/maikel.angueira/go-ms/services/notification-ms/adapter/driving/http"
	"github.com/maikel.angueira/go-ms/services/notification-ms/adapter/driving/http/handler"
	"github.com/maikel.angueira/go-ms/services/notification-ms/application/notification/create"
	"github.com/maikel.angueira/go-ms/services/notification-ms/application/notification/delete"
	"github.com/maikel.angueira/go-ms/services/notification-ms/application/notification/getbyid"
	"github.com/maikel.angueira/go-ms/services/notification-ms/application/notification/list"
	"github.com/maikel.angueira/go-ms/services/notification-ms/application/notification/update"
	"github.com/maikel.angueira/go-ms/shared/features/health"
	"github.com/maikel.angueira/go-ms/shared/utils/logger"
)

const (
	ServiceName    = "notification-ms"
	ServiceVersion = "1.0.0"
)

func main() {
	// Load configuration
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	log := logger.New(logger.Config{
		Level:  cfg.Log.Level,
		Format: cfg.Log.Format,
	})

	log.Info("starting service",
		slog.String("name", ServiceName),
		slog.String("version", ServiceVersion),
		slog.String("port", cfg.Server.Port),
	)

	// Connect to database
	dbConn, err := database.NewConnection(cfg.Database, log)
	if err != nil {
		log.Error("failed to connect to database", slog.Any("error", err))
		os.Exit(1)
	}
	defer func() {
		if err := dbConn.Close(); err != nil {
			log.Error("failed to close database connection", slog.Any("error", err))
		}
	}()

	// Run migrations
	if err := dbConn.Migrate(&model.NotificationModel{}); err != nil {
		log.Error("failed to run migrations", slog.Any("error", err))
		os.Exit(1)
	}
	log.Info("database migrations completed")

	// Initialize repository (driven adapter)
	notificationRepo := repository.NewNotificationRepository(dbConn.DB)

	// Initialize application handlers (use cases implementing inbound ports)
	createHandler := create.NewHandler(notificationRepo, log)
	getHandler := getbyid.NewHandler(notificationRepo, log)
	listHandler := list.NewHandler(notificationRepo, log)
	updateHandler := update.NewHandler(notificationRepo, log)
	deleteHandler := delete.NewHandler(notificationRepo, log)

	// Initialize HTTP handler (driving adapter)
	notificationHandler := handler.NewNotificationHandler(
		createHandler,
		getHandler,
		listHandler,
		updateHandler,
		deleteHandler,
	)

	// Initialize health handler
	healthHandler := health.NewHandler(ServiceName, ServiceVersion)

	// Initialize router
	router := appHttp.NewRouter(appHttp.RouterConfig{
		NotificationHandler: notificationHandler,
		HealthHandler:       healthHandler,
		Logger:              log,
		LogConfig: logger.Config{
			Level:  cfg.Log.Level,
			Format: cfg.Log.Format,
		},
	})

	// Create HTTP server
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router.Engine(),
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Info("HTTP server starting", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("failed to start server", slog.Any("error", err))
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server...")

	// Graceful shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Server.ShutdownTimeout)*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("server forced to shutdown", slog.Any("error", err))
	}

	log.Info("server exited gracefully")
}