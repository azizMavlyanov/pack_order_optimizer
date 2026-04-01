package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	goredis "github.com/redis/go-redis/v9"

	apppack "github.com/azizMavlyanov/pack_order_optimizer/internal/application/pack"
	domain "github.com/azizMavlyanov/pack_order_optimizer/internal/domain/pack"

	"github.com/azizMavlyanov/pack_order_optimizer/internal/infrastructure/config"
	httpapi "github.com/azizMavlyanov/pack_order_optimizer/internal/infrastructure/http"
	redisrepo "github.com/azizMavlyanov/pack_order_optimizer/internal/infrastructure/persistence/redis"
)

type App struct {
	server      *http.Server
	redisClient *goredis.Client
}

func NewApp() (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	redisClient := goredis.NewClient(&goredis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	repo := redisrepo.NewPackRepository(redisClient)

	if err := seedDefaultPackSizes(ctx, repo, cfg.DefaultPackSizes); err != nil {
		return nil, fmt.Errorf("seed default pack sizes: %w", err)
	}

	solver := domain.NewCalculationService()

	calculateOrderUC := apppack.NewCalculateOrderUseCase(repo, solver)
	getPackSizesUC := apppack.NewGetPackSizesUseCase(repo)
	updatePackSizesUC := apppack.NewUpdatePackSizesUseCase(repo)
	addPackSizeUC := apppack.NewAddPackSizeUseCase(repo)
	removePackSizeUC := apppack.NewRemovePackSizeUseCase(repo)

	handler := httpapi.NewHandler(
		calculateOrderUC,
		getPackSizesUC,
		updatePackSizesUC,
		addPackSizeUC,
		removePackSizeUC,
	)

	router := httpapi.NewRouter(handler)

	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &App{
		server:      server,
		redisClient: redisClient,
	}, nil
}

func (a *App) Run() error {
	if a.server == nil {
		return fmt.Errorf("server is not initialized")
	}

	err := a.server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

func (a *App) Shutdown(ctx context.Context) error {
	var shutdownErr error

	if a.server != nil {
		if err := a.server.Shutdown(ctx); err != nil {
			shutdownErr = err
		}
	}

	if a.redisClient != nil {
		if err := a.redisClient.Close(); err != nil && shutdownErr == nil {
			shutdownErr = err
		}
	}

	return shutdownErr
}

func seedDefaultPackSizes(
	ctx context.Context,
	repo domain.PackSizeRepository,
	defaults []int,
) error {
	current, err := repo.GetAll(ctx)
	if err != nil {
		return err
	}

	if len(current) > 0 {
		return nil
	}

	sizes := make([]domain.PackSize, 0, len(defaults))
	for _, raw := range defaults {
		size, err := domain.NewPackSize(raw)
		if err != nil {
			return fmt.Errorf("create default pack size %d: %w", raw, err)
		}
		sizes = append(sizes, size)
	}

	normalized, err := domain.NormalizePackSizes(sizes)
	if err != nil {
		return fmt.Errorf("normalize default pack sizes: %w", err)
	}

	if err := repo.ReplaceAll(ctx, normalized); err != nil {
		return fmt.Errorf("replace default pack sizes: %w", err)
	}

	return nil
}
