package v1

import (
	"context"
	"github.com/nawafswe/restaurants-service/internal/models"
	"github.com/nawafswe/restaurants-service/pkg/v1/external"
)

type ItemsRepo interface {
	Create(ctx context.Context, i models.MenuItem) (models.MenuItem, error)
	Get(ctx context.Context, id int64) (models.MenuItem, error)
	Update(ctx context.Context, id int64, i models.MenuItem) (models.MenuItem, error)
	List(ctx context.Context) ([]models.MenuItem, error)
	Delete(ctx context.Context, id int64) error
	GetItemsByIds(ctx context.Context, ids []int64) ([]models.MenuItem, error)
}

type RestaurantRepo interface {
	Create(ctx context.Context, i models.Restaurant) (models.Restaurant, error)
	Get(ctx context.Context, id int64) (models.Restaurant, error)
	Update(ctx context.Context, id int64, i models.Restaurant) (models.Restaurant, error)
	List(ctx context.Context) ([]models.Restaurant, error)
	Delete(ctx context.Context, id int64) error
}

type ItemsUseCase interface {
	ReserveItemStock(ctx context.Context, itemId int64, quantity int64) (models.MenuItem, error)
	ListItems(ctx context.Context) ([]models.MenuItem, error)
	ReleaseItemStock(ctx context.Context, itemId int64, quantity int64) (bool, error)
	CreateItem(ctx context.Context, i models.MenuItem) (models.MenuItem, error)
	GetItemById(ctx context.Context, id int64) (models.MenuItem, error)
	DeleteItemById(ctx context.Context, id int64) error
	GetItemsByIds(ctx context.Context, ids []int64) ([]models.MenuItem, error)
	HandleOrderCreatedEvent(ctx context.Context, order external.Order) error
	ReserveStockForOrderHandler(ctx context.Context)
}

type RestaurantUseCase interface {
	Create(ctx context.Context, i models.Restaurant) (models.Restaurant, error)
	Get(ctx context.Context, id int64) (models.Restaurant, error)
	Update(ctx context.Context, id int64, i models.Restaurant) (models.Restaurant, error)
	List(ctx context.Context) ([]models.Restaurant, error)
	Delete(ctx context.Context, id int64) error
}
