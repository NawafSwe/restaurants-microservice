package v1

import (
	"context"
	"github.com/nawafswe/restaurants-service/internal/models"
)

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

	ReceiveNewOrdersHandler(ctx context.Context)
}

//type RestaurantSaga interface {
//	ReceiveNewOrdersHandler(ctx context.Context)
//}
