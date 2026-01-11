package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/razedwell/go-base/internal/config"
	"github.com/razedwell/go-base/internal/database"
	"github.com/razedwell/go-base/internal/logger"
	userrepo "github.com/razedwell/go-base/internal/repository/user"
	"github.com/razedwell/go-base/internal/security"
	authsvc "github.com/razedwell/go-base/internal/service/auth"
	httptransport "github.com/razedwell/go-base/internal/transport/http"
	authhttp "github.com/razedwell/go-base/internal/transport/http/auth"
)

func main() {
	cfg := config.Load()
	logger.Init()

	db := database.NewPostgres(cfg.DatabaseURL)

	userRepo := userrepo.NewPostgresRepository(db)
	jwtManager := security.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiry)

	authService := authsvc.NewService(userRepo, jwtManager)
	authRoutes := authhttp.NewAuthRoutes(authService)

	// userService := usersvc.NewService(userRepo)
	// userRoutes := userhttp.NewUserRoutes(userService)

	server := httptransport.NewServer(
		cfg.ServerAddress,
		authRoutes,
		// userRoutes,
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Log.Println("HTTP server listening on", cfg.ServerAddress)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal(err)
		}
	}()

	<-ctx.Done()
	logger.Log.Println("Shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	server.Shutdown(shutdownCtx)
}
