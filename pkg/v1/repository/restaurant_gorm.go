package repo

import (
	"context"
	"fmt"
	"github.com/nawafswe/restaurants-service/internal/models"
	interfaces "github.com/nawafswe/restaurants-service/pkg/v1"
	"gorm.io/gorm"
)

type RestaurantRepoImpl struct {
	db *gorm.DB
}

func NewRestaurantRepo(db *gorm.DB) interfaces.RestaurantRepo {
	return &RestaurantRepoImpl{db: db}
}

func (r *RestaurantRepoImpl) Create(ctx context.Context, i models.Restaurant) (models.Restaurant, error) {
	tx := r.db.WithContext(ctx).Create(&i)
	if tx.Error != nil {
		return models.Restaurant{}, tx.Error
	}
	return i, nil
}

func (r *RestaurantRepoImpl) Get(ctx context.Context, id int64) (models.Restaurant, error) {
	var restaurant models.Restaurant
	tx := r.db.WithContext(ctx).Preload("MenuItems").Find(&restaurant, "id = ?", id)
	if tx.Error != nil {
		return models.Restaurant{}, fmt.Errorf("failed to get restaurant, err: %w", tx.Error)
	}
	if tx.RowsAffected == 0 {
		return models.Restaurant{}, fmt.Errorf("restaurant with id %v not found", id)
	}
	return restaurant, nil
}

func (r *RestaurantRepoImpl) Update(ctx context.Context, id int64, i models.Restaurant) (models.Restaurant, error) {
	var restaurant models.Restaurant
	// updating only generic fields,
	values := map[string]any{
		"name": i.Name,
	}
	tx := r.db.WithContext(ctx).Model(&restaurant).Where("id = ?", id).Updates(values)

	if tx.Error != nil {
		return models.Restaurant{}, fmt.Errorf("failed to update restaurant, err: %w", tx.Error)
	}

	if tx.RowsAffected == 0 {
		return models.Restaurant{}, fmt.Errorf("failed to update restaurant with id %v, make sure to provide valid restaurant id", id)
	}
	tx.Scan(&restaurant)
	return restaurant, nil
}

func (r *RestaurantRepoImpl) List(ctx context.Context) ([]models.Restaurant, error) {
	var restaurants []models.Restaurant
	tx := r.db.WithContext(ctx).Preload("MenuItems").Find(&restaurants)
	if tx.Error != nil {
		return []models.Restaurant{}, fmt.Errorf("error occurred while list restaurants, err: %w", tx.Error)
	}

	return restaurants, nil
}

func (r *RestaurantRepoImpl) Delete(ctx context.Context, id int64) error {
	tx := r.db.WithContext(ctx).Delete(&models.Restaurant{}, "id = ?", id)

	if tx.Error != nil {
		return fmt.Errorf("failed to delete restaurant, err %w", tx.Error)
	}
	if tx.RowsAffected == 0 {
		return fmt.Errorf("failed to delete restaurant with id %v, make sure to provide valid id", id)
	}

	return nil
}
