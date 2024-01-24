package repo

import (
	"context"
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

func (r *RestaurantRepoImpl) Create(ctx context.Context, i models.MenuItem) (models.MenuItem, error) {
	//TODO implement me
	panic("implement me")
}

func (r *RestaurantRepoImpl) Get(ctx context.Context, id int64) (models.Restaurant, error) {
	//TODO implement me
	panic("implement me")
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
