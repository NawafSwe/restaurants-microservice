package v1

import (
	"context"
	"github.com/nawafswe/warehouse-service/internal/models"
	pb "github.com/nawafswe/warehouse-service/proto"
)

type ItemsRepo interface {
	Create(i models.Item) (models.Item, error)
	Get(id int64) (models.Item, error)
	Update(id int64, i models.Item) (models.Item, error)
	List() ([]models.Item, error)
	Delete(id int64) error
	GetItemsByIds(ids []int64) ([]models.Item, error)
}

type ItemsUseCase interface {
	ReserveItemStock(itemId int64, quantity int64) (models.Item, error)
	ListItems() ([]models.Item, error)
	ReleaseItemStock(itemId int64, quantity int64) (bool, error)
	CreateItem(i models.Item) (models.Item, error)
	GetItemById(id int64) (models.Item, error)
	DeleteItemById(id int64) error
	GetItemsByIds(ids []int64) ([]models.Item, error)
	HandleOrderCreatedEvent(order *pb.Order) error
	ReserveStockForOrderHandler(ctx context.Context)
}

// type Messaging interface {

// }
