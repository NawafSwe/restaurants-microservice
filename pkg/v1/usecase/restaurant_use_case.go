package usecase

import (
	"context"
	"github.com/nawafswe/restaurants-service/internal/models"
	"github.com/nawafswe/restaurants-service/pkg/messaging"
	interfaces "github.com/nawafswe/restaurants-service/pkg/v1"
)

func NewRestaurantUseCase(repo interfaces.RestaurantRepo, pubSub messaging.MessageService) interfaces.RestaurantUseCase {
	return RestaurantUseCase{repo: repo, PubSub: pubSub}
}

type RestaurantUseCase struct {
	repo   interfaces.RestaurantRepo
	PubSub messaging.MessageService
}

func (r RestaurantUseCase) Create(ctx context.Context, i models.Restaurant) (models.Restaurant, error) {
	//TODO implement me
	panic("implement me")
}

func (r RestaurantUseCase) Get(ctx context.Context, id int64) (models.Restaurant, error) {
	//TODO implement me
	panic("implement me")
}

func (r RestaurantUseCase) Update(ctx context.Context, id int64, i models.Restaurant) (models.Restaurant, error) {
	//TODO implement me
	panic("implement me")
}

func (r RestaurantUseCase) List(ctx context.Context) ([]models.Restaurant, error) {
	//TODO implement me
	panic("implement me")
}

func (r RestaurantUseCase) Delete(ctx context.Context, id int64) error {
	//TODO implement me
	panic("implement me")
}
