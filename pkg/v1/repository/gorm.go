package repo

import (
	"github.com/nawafswe/warehouse-service/internal/models"
	interfaces "github.com/nawafswe/warehouse-service/pkg/v1"
	"gorm.io/gorm"
)

type ItemRepoImpl struct {
	db *gorm.DB
}

func New(db *gorm.DB) interfaces.ItemsRepo {
	return &ItemRepoImpl{db: db}
}

func (r *ItemRepoImpl) Create(i models.Item) (models.Item, error) {
	return models.Item{}, nil
}
func (r *ItemRepoImpl) Get(id int64) (models.Item, error) {
	return models.Item{}, nil
}
func (r *ItemRepoImpl) Update(id int64, i models.Item) (models.Item, error) {
	return models.Item{}, nil
}
func (r *ItemRepoImpl) List() ([]models.Item, error) {
	return []models.Item{}, nil
}

func (r *ItemRepoImpl) Delete(id int64) error {
	return nil
}
