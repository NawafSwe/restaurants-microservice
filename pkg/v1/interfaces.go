package v1

import (
	"context"
	"github.com/nawafswe/restaurants-service/internal/models"
)

type RestaurantOrderRepo interface {
	Create(ctx context.Context, o models.RestaurantOrder) (models.RestaurantOrder, error)
	Update(ctx context.Context, id int64, o models.RestaurantOrder) (models.RestaurantOrder, error)
}
type MenuItemRepo interface {
	Create(ctx context.Context, i models.MenuItem) (models.MenuItem, error)
	Get(ctx context.Context, id int64) (models.MenuItem, error)
	Update(ctx context.Context, id int64, i models.MenuItem) (models.MenuItem, error)
	List(ctx context.Context) ([]models.MenuItem, error)
	Delete(ctx context.Context, id int64) error
}
type RestaurantRepo interface {
	Create(ctx context.Context, i models.Restaurant) (models.Restaurant, error)
	Get(ctx context.Context, id int64) (models.Restaurant, error)
	Update(ctx context.Context, id int64, i models.Restaurant) (models.Restaurant, error)
	List(ctx context.Context) ([]models.Restaurant, error)
	Delete(ctx context.Context, id int64) error
}

type RestaurantUseCase interface {
	Create(ctx context.Context, i models.Restaurant) (models.Restaurant, error)
	Get(ctx context.Context, id int64) (models.Restaurant, error)
	UpdateGeneralInfo(ctx context.Context, id int64, i models.Restaurant) (models.Restaurant, error)
	List(ctx context.Context) ([]models.Restaurant, error)
	Delete(ctx context.Context, id int64) error

	// MenuItems use cases

	ListMenuItems(ctx context.Context) ([]models.MenuItem, error)
	GetMenuItem(ctx context.Context, id int64) (models.MenuItem, error)
	DeleteMenuItem(ctx context.Context, id int64) (models.MenuItem, error)
	AddMenuItem(ctx context.Context, i models.MenuItem) (models.MenuItem, error)
	UpdateMenuItem(ctx context.Context, i models.MenuItem) (models.MenuItem, error)
}

type RestaurantOrderUseCase interface {
	CreateNewOrder(ctx context.Context, o models.RestaurantOrder) (models.RestaurantOrder, error)
	UpdateOrderStatus(ctx context.Context, id int64, o models.RestaurantOrder) (models.RestaurantOrder, error)
}

// TODO: Evolve the saga, by adding further operations to notify order microservice about changes on the order.

type RestaurantOrderSaga interface {
	ReceiveNewOrdersHandler(ctx context.Context)
	// Should this be part of the aggregate under an operation called approve order, and after this being successful, it should be published via saga?
	//PublishOrderApproval(ctx context.Context, order models.RestaurantOrder)
}
