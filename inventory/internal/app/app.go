package app

import (
	"context"
	"errors"
	"fmt"
	"net"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"

	cfg "github.com/T1mofey4/microservices/inventory/internal/config"
	"github.com/T1mofey4/microservices/platform/pkg/closer"
	"github.com/T1mofey4/microservices/platform/pkg/health"
	"github.com/T1mofey4/microservices/platform/pkg/logger"
	inventoryV1 "github.com/T1mofey4/microservices/shared/pkg/proto/inventory/v1"
)

type App struct {
	diContainer *diContainer
	mongoClient *mongo.Client
	database    *mongo.Database
	grpcServer  *grpc.Server
	listener    net.Listener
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
	return a.runGRPCServer(ctx)
}

func (a *App) initDeps(ctx context.Context) error {
	inits := []func(context.Context) error{
		a.initLogger,
		a.initCloser,
		a.initMongo,
		a.initDI,
		a.initParts,
		a.initListener,
		a.initGRPCServer,
	}

	for _, f := range inits {
		err := f(ctx)
		if err != nil {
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

func (a *App) initMongo(ctx context.Context) error {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.AppConfig().Mongo.URI()))
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	closer.AddNamed("mongo db conn", func(ctx context.Context) error {
		err := client.Disconnect(ctx)
		if err != nil {
			return fmt.Errorf("mongo conn failed to disconnect: %w", err)
		}
		return nil
	})

	a.mongoClient = client
	a.database = client.Database(cfg.AppConfig().Mongo.Database())

	return nil
}

func (a *App) initDI(_ context.Context) error {
	a.diContainer = NewDiContainer(a.database)

	return nil
}

func (a *App) initParts(ctx context.Context) error {
	if err := a.diContainer.PartRepository().InitParts(ctx); err != nil {
		return fmt.Errorf("init parts failed: %w", err)
	}

	return nil
}

func (a *App) initListener(_ context.Context) error {
	listener, err := net.Listen("tcp", cfg.AppConfig().InventoryGRPC.Address())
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

func (a *App) initGRPCServer(ctx context.Context) error {
	a.grpcServer = grpc.NewServer(grpc.Creds(insecure.NewCredentials()))
	closer.AddNamed("gRPC server", func(ctx context.Context) error {
		a.grpcServer.GracefulStop()

		return nil
	})

	reflection.Register(a.grpcServer)

	health.RegisterService(a.grpcServer)

	inventoryV1.RegisterInventoryServiceServer(a.grpcServer, a.diContainer.InventoryV1API())

	return nil
}

func (a *App) runGRPCServer(ctx context.Context) error {
	logger.Info(ctx, fmt.Sprintf("🚀 gRPC InventoryService server listening on %s", cfg.AppConfig().InventoryGRPC.Address()))

	err := a.grpcServer.Serve(a.listener)
	if err != nil {
		return err
	}

	return nil
}
