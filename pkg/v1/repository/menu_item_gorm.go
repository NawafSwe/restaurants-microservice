package repo

import (
	"context"
	"github.com/nawafswe/restaurants-service/internal/models"
	interfaces "github.com/nawafswe/restaurants-service/pkg/v1"
	"gorm.io/gorm"
)

type MenuItemRepoImpl struct {
	db *gorm.DB
}

func (m MenuItemRepoImpl) Create(ctx context.Context, i models.Restaurant) (models.Restaurant, error) {
	//TODO implement me
	panic("implement me")
}

func (m MenuItemRepoImpl) Get(ctx context.Context, id int64) (models.Restaurant, error) {
	//TODO implement me
	panic("implement me")
}

func (m MenuItemRepoImpl) Update(ctx context.Context, id int64, i models.Restaurant) (models.Restaurant, error) {
	//TODO implement me
	panic("implement me")
}

func (m MenuItemRepoImpl) List(ctx context.Context) ([]models.Restaurant, error) {
	//TODO implement me
	panic("implement me")
}

func (m MenuItemRepoImpl) Delete(ctx context.Context, id int64) error {
	//TODO implement me
	panic("implement me")
}

func NewMenuItemRepo(db *gorm.DB) interfaces.MenuItemRepo {
	return MenuItemRepoImpl{db: db}
}
