package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	orderV1 "github.com/T1mofey4/microservices/order/internal/api/order/v1"
	inventoryV1 "github.com/T1mofey4/microservices/order/internal/client/grpc"
	"github.com/T1mofey4/microservices/order/internal/repository"
	orderRepo "github.com/T1mofey4/microservices/order/internal/repository/order"
	"github.com/T1mofey4/microservices/order/internal/service"
	orderService "github.com/T1mofey4/microservices/order/internal/service/order"
	orderOgenV1 "github.com/T1mofey4/microservices/shared/pkg/openapi/order/v1"
)

type diContainer struct {
	pool            *pgxpool.Pool
	inventoryClient inventoryV1.InventoryClient
	paymentClient   inventoryV1.PaymentClient

	orderRepository repository.OrderRepository
	orderService    service.OrderService
	orderV1API      orderOgenV1.Handler
}

func NewDiContainer(pool *pgxpool.Pool, inv inventoryV1.InventoryClient, pay inventoryV1.PaymentClient) *diContainer {
	return &diContainer{
		pool:            pool,
		inventoryClient: inv,
		paymentClient:   pay,
	}
}

func (d *diContainer) OrderRepository() repository.OrderRepository {
	if d.orderRepository == nil {
		d.orderRepository = orderRepo.NewOrderRepository(d.pool)
	}

	return d.orderRepository
}

func (d *diContainer) OrderService() service.OrderService {
	if d.orderService == nil {
		d.orderService = orderService.NewOrderService(
			d.OrderRepository(),
			d.inventoryClient,
			d.paymentClient,
		)
	}
	return d.orderService
}

func (d *diContainer) OrderV1API() orderOgenV1.Handler {
	if d.orderV1API == nil {
		d.orderV1API = orderV1.NewApi(d.OrderService())
	}

	return d.orderV1API
}
