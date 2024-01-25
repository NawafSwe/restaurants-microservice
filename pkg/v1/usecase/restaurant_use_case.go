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

func (u RestaurantUseCase) Create(ctx context.Context, i models.Restaurant) (models.Restaurant, error) {
	return u.repo.Create(ctx, i)
}

func (u RestaurantUseCase) Get(ctx context.Context, id int64) (models.Restaurant, error) {
	return u.repo.Get(ctx, id)
}

func (u RestaurantUseCase) UpdateGeneralInfo(ctx context.Context, id int64, i models.Restaurant) (models.Restaurant, error) {

	return u.repo.Update(ctx, id, models.Restaurant{Name: i.Name})
}

func (u RestaurantUseCase) List(ctx context.Context) ([]models.Restaurant, error) {
	return u.repo.List(ctx)

}

func (u RestaurantUseCase) Delete(ctx context.Context, id int64) error {
	return u.repo.Delete(ctx, id)
}
