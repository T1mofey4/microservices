package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	inventoryV1 "github.com/T1mofey4/microservices/order/internal/client/grpc/inventory/v1"
	paymentV1 "github.com/T1mofey4/microservices/order/internal/client/grpc/payment/v1"
	cfg "github.com/T1mofey4/microservices/order/internal/config"
	"github.com/T1mofey4/microservices/platform/pkg/closer"
	"github.com/T1mofey4/microservices/platform/pkg/logger"
	migratorDef "github.com/T1mofey4/microservices/platform/pkg/migrator"
	pgMigrator "github.com/T1mofey4/microservices/platform/pkg/migrator/pg"
	orderOgenV1 "github.com/T1mofey4/microservices/shared/pkg/openapi/order/v1"
)

type App struct {
	diContainer   *diContainer
	pgPool        *pgxpool.Pool
	migrator      migratorDef.Migrator
	inventoryConn *grpc.ClientConn
	paymentConn   *grpc.ClientConn
	httpServer    *http.Server
	listener      net.Listener
}

func New(ctx context.Context) (*App, error) {
	a := &App{}

	err := a.initDeps(ctx)
	if err != nil {
		return nil, err
	}

	return a, nil
}

func (a *App) Run(ctx context.Context) error {
	return a.runHTTPServer(ctx)
}

func (a *App) initDeps(ctx context.Context) error {
	inits := []func(context.Context) error{
		a.initLogger,
		a.initCloser,
		a.initPostgres,
		a.initMigrator,
		a.initInventoryClient,
		a.initPaymentClient,
		a.initDI,
		a.initHTTP,
		a.initListener,
	}

	for _, f := range inits {
		if err := f(ctx); err != nil {
			return err
		}
	}

	return nil
}

func (a *App) initLogger(_ context.Context) error {
	return logger.Init(
		cfg.AppConfig().Logger.Level(),
		cfg.AppConfig().Logger.AsJSON(),
	)
}

func (a *App) initCloser(_ context.Context) error {
	closer.SetLogger(logger.Logger())
	return nil
}

func (a *App) initPostgres(ctx context.Context) error {
	pool, err := pgxpool.New(ctx, cfg.AppConfig().Postgres.URI())
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("database is unavailable: %w", err)
	}

	closer.AddNamed("postgres pool", func(ctx context.Context) error {
		pool.Close()

		return nil
	})

	a.pgPool = pool

	return nil
}

func (a *App) initMigrator(ctx context.Context) error {
	db := stdlib.OpenDBFromPool(a.pgPool)

	a.migrator = pgMigrator.NewMigrator(db, cfg.AppConfig().Postgres.MigrationsDir())

	err := a.migrator.Up(ctx)
	if err != nil {
		return fmt.Errorf("database migration error: %w", err)
	}

	closer.AddNamed("postgres migrator", func(ctx context.Context) error {
		if err := db.Close(); err != nil {
			return fmt.Errorf("db close error: %w", err)
		}

		return nil
	})

	return nil
}

func (a *App) initInventoryClient(_ context.Context) error {
	inventoryConn, err := grpc.NewClient(
		cfg.AppConfig().InventoryGRPC.Address(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return fmt.Errorf("inventory client failed: %w", err)
	}

	closer.AddNamed("inventory grpc conn", func(ctx context.Context) error {
		if err := inventoryConn.Close(); err != nil {
			return fmt.Errorf("inventory client close failed: %w", err)
		}
		return nil
	})

	a.inventoryConn = inventoryConn

	return nil
}

func (a *App) initPaymentClient(_ context.Context) error {
	paymentConn, err := grpc.NewClient(
		cfg.AppConfig().PaymentGRPC.Address(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return fmt.Errorf("payment client failed: %w", err)
	}

	closer.AddNamed("payment grpc conn", func(ctx context.Context) error {
		if err := paymentConn.Close(); err != nil {
			return fmt.Errorf("payment client close failed: %w", err)
		}

		return nil
	})

	a.paymentConn = paymentConn

	return nil
}

func (a *App) initDI(_ context.Context) error {
	a.diContainer = NewDiContainer(
		a.pgPool,
		inventoryV1.NewInventoryClient(a.inventoryConn),
		paymentV1.NewPaymentClient(a.paymentConn),
	)

	return nil
}

func (a *App) initHTTP(_ context.Context) error {
	orderServer, err := orderOgenV1.NewServer(a.diContainer.OrderV1API())
	if err != nil {
		return fmt.Errorf("http server failed: %w", err)
	}

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(10 * time.Second))

	r.Mount("/", orderServer)

	a.httpServer = &http.Server{
		Addr:              cfg.AppConfig().OrderHTTP.Address(),
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	closer.AddNamed("http server", func(ctx context.Context) error {
		if err := a.httpServer.Shutdown(ctx); err != nil {
			return fmt.Errorf("http server shutdown failed: %w", err)
		}

		return nil
	})

	return nil
}

func (a *App) initListener(_ context.Context) error {
	listener, err := net.Listen("tcp", cfg.AppConfig().OrderHTTP.Address())
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	closer.AddNamed("tcp listener", func(ctx context.Context) error {
		lerr := listener.Close()
		if lerr != nil && !errors.Is(lerr, net.ErrClosed) {
			return lerr
		}

		return nil
	})

	a.listener = listener

	return nil
}

func (a *App) runHTTPServer(ctx context.Context) error {
	logger.Info(ctx, fmt.Sprintf("🚀 HTTP-сервер запущен на порту %s", cfg.AppConfig().OrderHTTP.Address()))

	if err := a.httpServer.Serve(a.listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("failed to serve HTTP server: %w", err)
	}

	return nil
}
