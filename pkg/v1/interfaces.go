package v1

import (
	"context"
	"github.com/nawafswe/restaurants-service/internal/models"
	"github.com/nawafswe/restaurants-service/pkg/v1/external"
)

type ItemsRepo interface {
	Create(ctx context.Context, i models.Item) (models.Item, error)
	Get(ctx context.Context, id int64) (models.Item, error)
	Update(ctx context.Context, id int64, i models.Item) (models.Item, error)
	List(ctx context.Context) ([]models.Item, error)
	Delete(ctx context.Context, id int64) error
	GetItemsByIds(ctx context.Context, ids []int64) ([]models.Item, error)
}

type ItemsUseCase interface {
	ReserveItemStock(ctx context.Context, itemId int64, quantity int64) (models.Item, error)
	ListItems(ctx context.Context) ([]models.Item, error)
	ReleaseItemStock(ctx context.Context, itemId int64, quantity int64) (bool, error)
	CreateItem(ctx context.Context, i models.Item) (models.Item, error)
	GetItemById(ctx context.Context, id int64) (models.Item, error)
	DeleteItemById(ctx context.Context, id int64) error
	GetItemsByIds(ctx context.Context, ids []int64) ([]models.Item, error)
	HandleOrderCreatedEvent(ctx context.Context, order external.Order) error
	ReserveStockForOrderHandler(ctx context.Context)
}

type RestaurantUseCase interface {
}
