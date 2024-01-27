package repo

import (
	"context"
	"fmt"
	"github.com/nawafswe/restaurants-service/internal/models"
	interfaces "github.com/nawafswe/restaurants-service/pkg/v1"
	"gorm.io/gorm"
)

type RestaurantOrderRepoImpl struct {
	db *gorm.DB
}

func NewRestaurantOrderRepo(db *gorm.DB) interfaces.RestaurantOrderRepo {
	return &RestaurantOrderRepoImpl{db: db}
}

func (r *RestaurantOrderRepoImpl) Create(ctx context.Context, o models.RestaurantOrder) (models.RestaurantOrder, error) {
	tx := r.db.WithContext(ctx).Create(&o)
	if tx.Error != nil {
		return models.RestaurantOrder{}, fmt.Errorf("failed to create a new order for restaurant, err: %w", tx.Error)
	}
	if tx.RowsAffected == 0 {
		return models.RestaurantOrder{}, fmt.Errorf("failed to create a new order for restaurant with id %v, please try again later", o.RestaurantId)
	}
	tx.Scan(&o)
	return o, nil
}
func (r *RestaurantOrderRepoImpl) Update(ctx context.Context, id int64, o models.RestaurantOrder) (models.RestaurantOrder, error) {
	tx := r.db.WithContext(ctx).Model(&o).Where("id = ?", id).Updates(map[string]any{
		"status": o.Status,
	})
	if tx.Error != nil {
		return models.RestaurantOrder{}, fmt.Errorf("failed to update order with id %v, error %w", id, tx.Error)
	}
	if tx.RowsAffected == 0 {
		return models.RestaurantOrder{}, fmt.Errorf("failed to update order with id %v, please try again", id)
	}

	tx.Scan(&o)
	return o, nil
}
