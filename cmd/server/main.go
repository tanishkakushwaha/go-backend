package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"go.uber.org/zap"

	"github.com/tanishkakushwaha/user-age-api/config"
	"github.com/tanishkakushwaha/user-age-api/db"
	sqlcdb "github.com/tanishkakushwaha/user-age-api/db/sqlc"
	"github.com/tanishkakushwaha/user-age-api/internal/handler"
	"github.com/tanishkakushwaha/user-age-api/internal/logger"
	"github.com/tanishkakushwaha/user-age-api/internal/middleware"
	"github.com/tanishkakushwaha/user-age-api/internal/models"
	"github.com/tanishkakushwaha/user-age-api/internal/repository"
	"github.com/tanishkakushwaha/user-age-api/internal/routes"
	"github.com/tanishkakushwaha/user-age-api/internal/service"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()

	log, err := logger.New(cfg.Env)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to init logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync() //nolint:errcheck

	pool, err := connect(context.Background(), cfg.DatabaseURL, log)
	if err != nil {
		log.Fatal("failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	if err := db.Migrate(cfg.DatabaseURL); err != nil {
		log.Fatal("failed to apply migrations", zap.Error(err))
	}
	log.Info("migrations applied")

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			var fe *fiber.Error
			if e, ok := err.(*fiber.Error); ok {
				fe = e
				code = e.Code
			}
			msg := "internal server error"
			if fe != nil && code < fiber.StatusInternalServerError {
				msg = fe.Message
			}
			return c.Status(code).JSON(models.ErrorResponse{Error: msg})
		},
	})

	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger(log))
	app.Get("/healthz", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	repo := repository.NewUserRepository(sqlcdb.New(pool))
	svc := service.NewUserService(repo, log)
	h := handler.NewUserHandler(svc, log)
	routes.Register(app, h)

	go func() {
		if err := app.Listen(":" + cfg.Port); err != nil {
			log.Fatal("server error", zap.Error(err))
		}
	}()
	log.Info("server started", zap.String("port", cfg.Port))

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Info("shutting down")
	if err := app.ShutdownWithTimeout(5 * time.Second); err != nil {
		log.Error("graceful shutdown failed", zap.Error(err))
	}
}

// connect opens a pgx pool and pings it, retrying briefly so the app can
// start alongside a database container that is still booting.
func connect(ctx context.Context, databaseURL string, log *zap.Logger) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	for attempt := 1; ; attempt++ {
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		err = pool.Ping(pingCtx)
		cancel()
		if err == nil {
			return pool, nil
		}
		if attempt >= 10 {
			pool.Close()
			return nil, err
		}
		log.Warn("database not ready, retrying", zap.Int("attempt", attempt), zap.Error(err))
		time.Sleep(time.Second)
	}
}
