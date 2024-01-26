package usecase

import (
	"context"
	"github.com/nawafswe/restaurants-service/internal/models"
	"github.com/nawafswe/restaurants-service/pkg/messaging"
	interfaces "github.com/nawafswe/restaurants-service/pkg/v1"
)

type RestaurantOrderUseCaseImpl struct {
	pubSub messaging.MessageService
	repo   interfaces.RestaurantOrderRepo
}

func (r RestaurantOrderUseCaseImpl) CreateNewOrder(ctx context.Context, o models.RestaurantOrder) (models.RestaurantOrder, error) {
	// TODO: needs validation, like restaurant id, and items availability, and do these queries in bulk not n+1 query,
	// TODO: Google about optimization for gorm
	return r.repo.Create(ctx, o)
}

func (r RestaurantOrderUseCaseImpl) UpdateOrderStatus(ctx context.Context, id int64, o models.RestaurantOrder) (models.RestaurantOrder, error) {
	return r.repo.Update(ctx, id, o)
}

func NewRestaurantOrderUseCase(pubSub messaging.MessageService, repo interfaces.RestaurantOrderRepo) interfaces.RestaurantOrderUseCase {

	return RestaurantOrderUseCaseImpl{
		pubSub: pubSub,
		repo:   repo,
	}
}
