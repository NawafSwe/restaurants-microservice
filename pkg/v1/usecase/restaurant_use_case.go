package usecase

import (
	"cloud.google.com/go/pubsub"
	"context"
	"fmt"
	"github.com/nawafswe/restaurants-service/internal/models"
	"github.com/nawafswe/restaurants-service/pkg/messaging"
	interfaces "github.com/nawafswe/restaurants-service/pkg/v1"
	"log"
)

func NewRestaurantUseCase(restaurantRepo interfaces.RestaurantRepo, menuItemRepo interfaces.MenuItemRepo, pubSub messaging.MessageService) interfaces.RestaurantUseCase {
	return RestaurantUseCase{restaurantRepo: restaurantRepo, menuItemRepo: menuItemRepo, PubSub: pubSub}
}

type RestaurantUseCase struct {
	restaurantRepo interfaces.RestaurantRepo
	menuItemRepo   interfaces.MenuItemRepo
	PubSub         messaging.MessageService
}

func (r RestaurantUseCase) Create(ctx context.Context, i models.Restaurant) (models.Restaurant, error) {
	return r.restaurantRepo.Create(ctx, i)
}

func (r RestaurantUseCase) Get(ctx context.Context, id int64) (models.Restaurant, error) {
	return r.restaurantRepo.Get(ctx, id)
}

func (r RestaurantUseCase) UpdateGeneralInfo(ctx context.Context, id int64, i models.Restaurant) (models.Restaurant, error) {

	return r.restaurantRepo.Update(ctx, id, models.Restaurant{Name: i.Name})
}

func (r RestaurantUseCase) List(ctx context.Context) ([]models.Restaurant, error) {
	return r.restaurantRepo.List(ctx)

}

func (r RestaurantUseCase) Delete(ctx context.Context, id int64) error {
	return r.restaurantRepo.Delete(ctx, id)
}

func (r RestaurantUseCase) ListMenuItems(ctx context.Context) ([]models.MenuItem, error) {
	return []models.MenuItem{}, nil
}
func (r RestaurantUseCase) GetMenuItem(ctx context.Context, id int64) (models.MenuItem, error) {
	return models.MenuItem{}, nil
}

func (r RestaurantUseCase) DeleteMenuItem(ctx context.Context, id int64) (models.MenuItem, error) {
	return models.MenuItem{}, nil
}

func (r RestaurantUseCase) AddMenuItem(ctx context.Context, i models.MenuItem) (models.MenuItem, error) {
	if _, err := r.restaurantRepo.Get(ctx, int64(i.RestaurantId)); err != nil {
		return models.MenuItem{}, fmt.Errorf("given restaurant id %v is invalid, err: %w", i.RestaurantId, err)

	}
	return r.menuItemRepo.Create(ctx, i)
}
func (r RestaurantUseCase) UpdateMenuItem(ctx context.Context, i models.MenuItem) (models.MenuItem, error) {
	return models.MenuItem{}, nil
}

// ReceiveNewOrdersHandler
// a function will handle incoming customer orders and will notify the restaurant about new orders
func (r RestaurantUseCase) ReceiveNewOrdersHandler(ctx context.Context) {
	subId := "createOrderRequest"
	s, err := r.PubSub.GetSubscription(ctx, subId)
	if err != nil {
		log.Printf("failed in ReceiveNewOrdersHandler, err: %v\n", err)
		return
	}
	log.Printf("========= Receiving new Messages for %v =========\n", subId)
	err = s.Receive(ctx, func(_ context.Context, msg *pubsub.Message) {
		log.Printf("========= Received message with id %v =========\n", msg.Attributes["correlation-id"])
		log.Printf("=========  Recieved message payload %v ========= \n", string(msg.Data))
		msg.Ack()
	})
	if err != nil {
		log.Printf("encountered unhandled error while receiving messages on sub: %v, err: %v\n", subId, err)
		return
	}
}
