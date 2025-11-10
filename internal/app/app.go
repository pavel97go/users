package app

import (
	"context"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pavel97go/users/internal/config"
	"github.com/pavel97go/users/internal/repository/postgres"
	httptransport "github.com/pavel97go/users/internal/transport/http"
	"github.com/pavel97go/users/internal/usecase"
)

type App struct {
	fiber *fiber.App
	cfg   *config.Config
	db    *pgxpool.Pool
}

func NewApp(cfg *config.Config) (*App, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DB.ConnString())
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	repos := postgres.NewRepositories(pool)
	userUC := usecase.NewUserUsecase(
		repos.UserRepo,
		repos.TaskRepo,
		repos.UserTaskRepo,
	)

	app := fiber.New(fiber.Config{
		AppName:               "UsersRewards",
		CaseSensitive:         true,
		StrictRouting:         false,
		DisableStartupMessage: false,
	})

	httptransport.RegisterRoutes(app, cfg, userUC)

	log.Printf("app initialized (env=%s)", cfg.Env)

	return &App{
		fiber: app,
		cfg:   cfg,
		db:    pool,
	}, nil
}

func (a *App) Run() error {
	defer a.db.Close()

	addr := a.cfg.HTTP.Addr()
	log.Println("starting http server on", addr)

	return a.fiber.Listen(addr)
}
