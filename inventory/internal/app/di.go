package app

import (
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/T1mofey4/microservices/inventory/internal/repository"
	"github.com/T1mofey4/microservices/inventory/internal/service"
)

type diContainer struct {
	database *mongo.Database

	partRepository repository.PartRepository
	partService    service.PartService
}

func NewDiContainer(mongoClient *mongo.Client, database *mongo.Database) *diContainer {
	return
}
