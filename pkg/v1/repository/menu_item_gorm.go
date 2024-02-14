package repo

import (
	"context"
	"errors"
	"fmt"
	"github.com/nawafswe/restaurants-service/internal/models"
	interfaces "github.com/nawafswe/restaurants-service/pkg/v1"
	"gorm.io/gorm"
)

type MenuItemRepoImpl struct {
	db *gorm.DB
}

func (m MenuItemRepoImpl) Create(ctx context.Context, i models.MenuItem) (models.MenuItem, error) {

	tx := m.db.WithContext(ctx).Create(&i)
	if tx.Error != nil {
		return models.MenuItem{}, fmt.Errorf("failed to create a new menu item for restaurant %v, err: %w", i.RestaurantId, tx.Error)
	}
	if tx.RowsAffected == 0 {
		return models.MenuItem{}, fmt.Errorf("something went wrong, failed to create a new menu item for restaurant with id %v, please try again later", i.RestaurantId)
	}

	return i, nil
}

func (m MenuItemRepoImpl) Get(ctx context.Context, id int64, restaurantId int64) (models.MenuItem, error) {
	var item models.MenuItem
	tx := m.db.WithContext(ctx).Find(&item, "id = ? AND restaurant_id = ?", id, restaurantId)
	if tx.Error != nil {
		return models.MenuItem{}, fmt.Errorf("failed to get menu item, err: %w", tx.Error)
	}
	if tx.RowsAffected == 0 {
		return models.MenuItem{}, fmt.Errorf("no match with the given menu item and restaurant id")
	}

	return item, nil
}

func (m MenuItemRepoImpl) Update(ctx context.Context, i models.MenuItem) (models.MenuItem, error) {
	var updatedItem models.MenuItem
	tx := m.db.WithContext(ctx).Model(&updatedItem).Where("id = ? ", i.ID).Updates(map[string]any{
		"name":         i.Name,
		"price":        i.Price,
		"is_available": i.IsAvailable,
	})
	if tx.Error != nil {
		return models.MenuItem{}, fmt.Errorf("cannot update menu item, error: %w", tx.Error)
	}

	if tx.RowsAffected == 0 {
		return models.MenuItem{}, fmt.Errorf("no matched menu item with id %v and restaurant id %v", i.ID, i.RestaurantId)
	}
	tx.Scan(&updatedItem)
	return updatedItem, nil
}

func (m MenuItemRepoImpl) List(ctx context.Context, restaurantId int64) ([]models.MenuItem, error) {
	var items []models.MenuItem
	tx := m.db.WithContext(ctx).Model(&models.MenuItem{}).Where("restaurant_id = ?", restaurantId)

	if tx.Error != nil {
		return []models.MenuItem{}, fmt.Errorf("failed reteriving menu items, err: %w", tx.Error)
	}
	tx.Scan(&items)
	return items, nil

}

func (m MenuItemRepoImpl) Delete(ctx context.Context, id int64, restaurantId int64) error {

	tx := m.db.WithContext(ctx).Delete(&models.MenuItem{}, "restaurant_id = ? AND id = ? ", restaurantId, id)
	if tx.Error != nil {
		return fmt.Errorf("failed to fetch menu items for restaurant with id %v, err: %w", restaurantId, tx.Error)
	}
	if tx.RowsAffected == 0 {
		return fmt.Errorf("no matched menu items for menu item id %v and restaurant id %v", id, restaurantId)
	}
	return nil
}
func (m MenuItemRepoImpl) ItemsAvailability(ctx context.Context, ids []int64) ([]models.MenuItem, error) {
	var items []models.MenuItem
	tx := m.db.WithContext(ctx).Where("id in (?) AND is_available = ?", ids, true).Find(&items)
	if tx.Error != nil {
		return []models.MenuItem{}, fmt.Errorf("failed to get menu items, err: %w", tx.Error)
	}
	if tx.RowsAffected == 0 {
		return []models.MenuItem{}, errors.New("invalid ids were given")
	}

	return items, nil
}
func NewMenuItemRepo(db *gorm.DB) interfaces.MenuItemRepo {
	return MenuItemRepoImpl{db: db}
}
