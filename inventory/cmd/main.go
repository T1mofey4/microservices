package main

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/T1mofey4/microservices/inventory/internal/app"
	"github.com/T1mofey4/microservices/inventory/internal/config"
	"github.com/T1mofey4/microservices/platform/pkg/closer"
	"github.com/T1mofey4/microservices/platform/pkg/logger"
)

// const grpcPort = 50051

const configPath = "./deploy/compose/inventory/.env"

func main() {
	// if err := run(); err != nil {
	// 	log.Fatal(err)
	// }

	err := config.Load(configPath)
	if err != nil {
		panic(fmt.Errorf("failed to load config: %w", err))
	}

	appCtx, appCancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer appCancel()
	defer gracefulShutdown()

	closer.Configure(syscall.SIGINT, syscall.SIGTERM)

	a, err := app.New(appCtx)
	if err != nil {
		logger.Error(appCtx, "❌ Не удалось создать приложение", zap.Error(err))

		return
	}

	err = a.Run(appCtx)
	if err != nil {
		logger.Error(appCtx, "❌ Ошибка при работе приложения", zap.Error(err))
	}
}

func gracefulShutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := closer.CloseAll(ctx); err != nil {
		logger.Error(ctx, "❌ Ошибка при завершении работы", zap.Error(err))
	}
}

// func run() error {
// 	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
// 	defer stop()

// 	err := godotenv.Load("../.env")
// 	if err != nil {
// 		return fmt.Errorf("failed to load .env file: %w", err)
// 	}

// 	dbURI := os.Getenv("MONGO_URI")

// 	client, err := mongo.Connect(ctx, options.Client().ApplyURI(dbURI))
// 	if err != nil {
// 		return fmt.Errorf("failed to connect to database: %w", err)
// 	}

// 	defer func() {
// 		dtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
// 		defer cancel()

// 		cerr := client.Disconnect(dtx)
// 		if cerr != nil {
// 			log.Printf("failed to disconnect: %v\n", cerr)
// 		}
// 	}()

// 	err = client.Ping(ctx, nil)
// 	if err != nil {
// 		return fmt.Errorf("failed to ping database: %w", err)
// 	}

// 	db := client.Database("inventory-service")

// 	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", grpcPort))
// 	if err != nil {
// 		return fmt.Errorf("failed to listen: %w", err)
// 	}
// 	defer func() {
// 		if cerr := lis.Close(); cerr != nil {
// 			log.Printf("failed to close listener: %v", cerr)
// 		}
// 	}()

// 	s := grpc.NewServer()

// 	repo := repo.NewPartRepository(db)
// 	// напролняем базу тестовыми значениями
// 	if err = repo.InitParts(ctx); err != nil {
// 		return fmt.Errorf("init parts failed: %w", err)
// 	}

// 	service := service.NewService(repo)
// 	api := apiV1.NewApi(service)

// 	inventoryV1.RegisterInventoryServiceServer(s, api)

// 	// Включаем рефлексию для отладки
// 	reflection.Register(s)

// 	go func() {
// 		log.Printf("gRPC server listening on %d\n", grpcPort)
// 		err := s.Serve(lis)
// 		if err != nil {
// 			log.Printf("failed to serve: %v\n", err)
// 			return
// 		}
// 	}()

// 	// Graceful shutdown
// 	// quit := make(chan os.Signal, 1)
// 	// signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
// 	// <-quit
// 	<-ctx.Done()
// 	log.Println("Shutting down gRPC server...")
// 	s.GracefulStop()
// 	log.Println("Server stopped")

// 	return nil
// }
