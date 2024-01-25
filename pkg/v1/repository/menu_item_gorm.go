package repo

//
//import (
//	"context"
//	"errors"
//	"fmt"
//	"log"
//	"time"
//
//	"github.com/nawafswe/restaurants-service/internal/models"
//	interfaces "github.com/nawafswe/restaurants-service/pkg/v1"
//	"gorm.io/gorm"
//)
//
//type ItemRepoImpl struct {
//	db *gorm.DB
//}
//
//func NewItemRepo(db *gorm.DB) interfaces.ItemsRepo {
//	return &ItemRepoImpl{db: db}
//}
//
//func (r *ItemRepoImpl) Create(ctx context.Context, i models.MenuItem) (models.MenuItem, error) {
//	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
//	defer cancel()
//	tx := r.db.WithContext(ctx).Create(&i)
//	if tx.Error != nil {
//		return i, tx.Error
//	}
//
//	if tx.RowsAffected == 0 {
//		return i, errors.New("failed to create item")
//	}
//	return i, nil
//}
//func (r *ItemRepoImpl) Get(ctx context.Context, id int64) (models.MenuItem, error) {
//
//	var item models.MenuItem
//	ctx, cancel := context.WithTimeout(ctx, time.Second*3)
//	defer cancel()
//
//	tx := r.db.WithContext(ctx).Find(&item, "id = ?", id)
//
//	// TODO: Maybe I use sentinel errors
//	if err := tx.Error; err != nil {
//		return item, err
//	}
//	if tx.RowsAffected == 0 {
//		return item, fmt.Errorf("item with id %v not found", id)
//	}
//	return item, nil
//}
//func (r *ItemRepoImpl) Update(ctx context.Context, id int64, i models.MenuItem) (models.MenuItem, error) {
//
//	ctx, cancel := context.WithTimeout(ctx, time.Second*1)
//	defer cancel()
//	var updatedItem models.MenuItem
//	//tx := r.db.WithContext(ctx).Model(&updatedItem).Where("id = ?", id).Updates(models.MenuItem{Quantity: i.Quantity})
//
//	//if tx.Error != nil {
//	//	return i, tx.Error
//	//}
//	//if tx.RowsAffected == 0 {
//	//	return i, fmt.Errorf("item with id: %v not found", id)
//	//}
//	//
//	//tx.Scan(&updatedItem)
//	return updatedItem, nil
//
//}
//func (r *ItemRepoImpl) List(ctx context.Context) ([]models.MenuItem, error) {
//	ctx, cancel := context.WithTimeout(ctx, time.Second*1)
//	defer cancel()
//
//	var items []models.MenuItem
//	tx := r.db.WithContext(ctx).Find(&items)
//	if err := tx.Error; err != nil {
//		return items, err
//	}
//	return items, nil
//}
//
//func (r *ItemRepoImpl) Delete(ctx context.Context, id int64) error {
//	ctx, cancel := context.WithTimeout(ctx, time.Second*1)
//	defer cancel()
//	var item models.MenuItem
//	tx := r.db.WithContext(ctx).Delete(&item, "id = ?", id)
//
//	if tx.Error != nil {
//		log.Printf("err : %v\n", tx.Error.Error())
//		return tx.Error
//	}
//	if tx.RowsAffected == 0 {
//		return fmt.Errorf("failed to delete item with id: %v, probably not found", id)
//	}
//	return nil
//}
//
//func (r *ItemRepoImpl) GetItemsByIds(ctx context.Context, ids []int64) ([]models.MenuItem, error) {
//	ctx, cancel := context.WithTimeout(ctx, time.Second*3)
//	defer cancel()
//
//	var items []models.MenuItem
//	tx := r.db.WithContext(ctx).Where("id IN (?)", ids).Find(&items)
//	if tx.Error != nil {
//		// wrapping the error
//		return items, fmt.Errorf("db error %w", tx.Error)
//	}
//	if tx.RowsAffected == 0 {
//		return items, fmt.Errorf("items with sku %v, not found", ids)
//	}
//
//	return items, nil
//}
