package usecase

import (
	"github.com/nawafswe/restaurants-service/pkg/messaging"
	interfaces "github.com/nawafswe/restaurants-service/pkg/v1"
)

type RestaurantUseCase struct {
	repo   interfaces.RestaurantUseCase
	PubSub messaging.MessageService
}
