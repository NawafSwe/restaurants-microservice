package usecase

import (
	"context"
	"fmt"
	"github.com/nawafswe/restaurants-service/internal/models"
	"github.com/nawafswe/restaurants-service/pkg/messaging"
	interfaces "github.com/nawafswe/restaurants-service/pkg/v1"
)

// TODO: Implement the menu item logic, and consider adding new rpc services to execute those use cases

func NewRestaurantUseCase(restaurantRepo interfaces.RestaurantRepo, menuItemRepo interfaces.MenuItemRepo, messageBus messaging.MessageService) interfaces.RestaurantUseCase {
	return RestaurantUseCase{restaurantRepo: restaurantRepo, menuItemRepo: menuItemRepo, messageBus: messageBus}
}

type RestaurantUseCase struct {
	restaurantRepo interfaces.RestaurantRepo
	menuItemRepo   interfaces.MenuItemRepo
	messageBus     messaging.MessageService
}

func (r RestaurantUseCase) Create(ctx context.Context, i models.Restaurant) (models.Restaurant, error) {
	return r.restaurantRepo.Create(ctx, i)
}

func (r RestaurantUseCase) Get(ctx context.Context, id int64) (models.Restaurant, error) {
	return r.restaurantRepo.Get(ctx, id)
}

func (r RestaurantUseCase) UpdateGeneralInfo(ctx context.Context, id int64, i models.Restaurant) (models.Restaurant, error) {

	return r.restaurantRepo.Update(ctx, id, models.Restaurant{Name: i.Name})
}

func (r RestaurantUseCase) List(ctx context.Context) ([]models.Restaurant, error) {
	return r.restaurantRepo.List(ctx)

}

func (r RestaurantUseCase) Delete(ctx context.Context, id int64) error {
	return r.restaurantRepo.Delete(ctx, id)
}

func (r RestaurantUseCase) ListMenuItems(ctx context.Context, restaurantId int64) ([]models.MenuItem, error) {
	return r.menuItemRepo.List(ctx, restaurantId)
}
func (r RestaurantUseCase) GetMenuItem(ctx context.Context, id int64) (models.MenuItem, error) {
	return models.MenuItem{}, nil
}

func (r RestaurantUseCase) DeleteMenuItem(ctx context.Context, item models.MenuItem) error {
	return r.menuItemRepo.Delete(ctx, int64(item.ID), int64(item.RestaurantId))
}

func (r RestaurantUseCase) AddMenuItem(ctx context.Context, i models.MenuItem) (models.MenuItem, error) {
	if _, err := r.restaurantRepo.Get(ctx, int64(i.RestaurantId)); err != nil {
		return models.MenuItem{}, fmt.Errorf("given restaurant id %v is invalid, err: %w", i.RestaurantId, err)

	}
	return r.menuItemRepo.Create(ctx, i)
}
func (r RestaurantUseCase) UpdateMenuItem(ctx context.Context, i models.MenuItem) (models.MenuItem, error) {
	if _, err := r.restaurantRepo.Get(ctx, int64(i.RestaurantId)); err != nil {
		return models.MenuItem{}, fmt.Errorf("failed to update menu item, invalid restaurant id given, err: %v", err)
	}

	return models.MenuItem{}, nil
}
