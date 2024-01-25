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
	tx := r.db.WithContext(ctx).Find(restaurant, "WHERE id = ?", id)
	if tx.Error != nil {
		return models.Restaurant{}, fmt.Errorf("failed to Get restaurant, err: %w", tx.Error)
	}
	if tx.RowsAffected == 0 {
		return models.Restaurant{}, fmt.Errorf("restaurant with id %v not found", id)
	}
	return restaurant, nil
}

func (r *RestaurantRepoImpl) Update(ctx context.Context, id int64, i models.Restaurant) (models.Restaurant, error) {
	//TODO implement me
	panic("implement me")
}

func (r *RestaurantRepoImpl) List(ctx context.Context) ([]models.Restaurant, error) {
	//TODO implement me
	panic("implement me")
}

func (r *RestaurantRepoImpl) Delete(ctx context.Context, id int64) error {
	//TODO implement me
	panic("implement me")
}
