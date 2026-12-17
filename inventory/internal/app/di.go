package app

import (
	"go.mongodb.org/mongo-driver/mongo"

	apiV1 "github.com/T1mofey4/microservices/inventory/internal/api/inventory/v1"
	"github.com/T1mofey4/microservices/inventory/internal/repository"
	inventoryRepo "github.com/T1mofey4/microservices/inventory/internal/repository/part"
	"github.com/T1mofey4/microservices/inventory/internal/service"
	inventoryService "github.com/T1mofey4/microservices/inventory/internal/service/part"
	inventoryV1 "github.com/T1mofey4/microservices/shared/pkg/proto/inventory/v1"
)

type diContainer struct {
	database *mongo.Database

	partRepository repository.PartRepository
	partService    service.PartService
	inventoryV1API inventoryV1.InventoryServiceServer
}

func NewDiContainer(database *mongo.Database) *diContainer {
	return &diContainer{database: database}
}

func (d *diContainer) PartRepository() repository.PartRepository {
	if d.partRepository == nil {
		d.partRepository = inventoryRepo.NewPartRepository(d.database)
	}

	return d.partRepository
}

func (d *diContainer) PartService() service.PartService {
	if d.partService == nil {
		d.partService = inventoryService.NewService(d.PartRepository())
	}

	return d.partService
}

func (d *diContainer) InventoryV1API() inventoryV1.InventoryServiceServer {
	if d.inventoryV1API == nil {
		d.inventoryV1API = apiV1.NewApi(d.PartService())
	}

	return d.inventoryV1API
}
