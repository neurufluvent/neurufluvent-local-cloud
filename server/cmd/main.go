package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	coremiddlewares "neurufluventlocalcloud/server/cmd/http/middlewares"
	_ "neurufluventlocalcloud/server/docs"
	postgres "neurufluventlocalcloud/server/internal/drivers"
	authhttp "neurufluventlocalcloud/server/internal/http"
	middleware "neurufluventlocalcloud/server/internal/http/middlewares"
	userdata "neurufluventlocalcloud/server/internal/users/data"
	service "neurufluventlocalcloud/server/internal/users/services"

	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("application error: %v", err)
	}
}

// @title           Go Backend Learning API
// @version         1.0
// @description     Authentication and User Management API.
// @host            localhost:8080
// @BasePath        /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите токен в формате: Bearer <ваш_токен>
func run() error {
	// Database
	db, err := postgres.CreateConnection()
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	if err := db.AutoMigrate(&userdata.UserEntity{}); err != nil {
		return err
	}

	log.Println("Database migrations completed")

	// Dependencies
	userRepo := userdata.NewUserRepository(db)
	authService := service.NewAuthService(userRepo)
	authHandler := authhttp.NewAuthHandler(authService)

	// Router
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/auth/login", authHandler.Login)

	userHandler := authhttp.NewUserHandler(authService)
	mux.Handle(
		"GET /api/users/me",
		middleware.JWTAuth(authService)(
			http.HandlerFunc(userHandler.GetProfile),
		),
	)

	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

	// HTTP Server
	server := &http.Server{
		Addr:         ":8080",
		Handler:      coremiddlewares.RequestID()(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	go func() {
		log.Println("Server started on :8080")

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	<-ctx.Done()

	log.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	return server.Shutdown(shutdownCtx)
}
