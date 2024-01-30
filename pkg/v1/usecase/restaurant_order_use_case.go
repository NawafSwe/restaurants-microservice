package usecase

import (
	"cloud.google.com/go/pubsub"
	"context"
	"fmt"
	"github.com/nawafswe/restaurants-service/internal/models"
	"github.com/nawafswe/restaurants-service/pkg/messaging"
	interfaces "github.com/nawafswe/restaurants-service/pkg/v1"
	pb "github.com/nawafswe/restaurants-service/proto"
	"google.golang.org/protobuf/proto"
	"log"
)

// maybe simplifying this into a service to coordinate specific operation and utilize those dependencies
//when needed only, and keep the RestaurantOrderUseCaseImpl too focused on itself
// But sure this will introduce additional layer = added complexity

type RestaurantOrderUseCaseImpl struct {
	messageBus          messaging.MessageService
	restaurantOrderRepo interfaces.RestaurantOrderRepo
	restaurantRepo      interfaces.RestaurantRepo
	menuItemsRepo       interfaces.MenuItemRepo
}

func (r RestaurantOrderUseCaseImpl) CreateNewOrder(ctx context.Context, o models.RestaurantOrder) (models.RestaurantOrder, error) {
	_, err := r.restaurantRepo.Get(ctx, int64(o.RestaurantId))
	if err != nil {
		return models.RestaurantOrder{}, fmt.Errorf("failed to create new restaurant order, err: %w", err)
	}
	var itemsIds []int64
	for _, i := range o.OrderedItems {
		itemsIds = append(itemsIds, int64(i.MenuItemId))
	}
	queriedItems, err := r.menuItemsRepo.ItemsAvailability(ctx, itemsIds)
	if err != nil {
		return models.RestaurantOrder{}, fmt.Errorf("failed to create new restaurant order, err: %w", err)
	}
	if len(queriedItems) != len(itemsIds) {
		return models.RestaurantOrder{}, fmt.Errorf("the following items ids not avilable")
	}
	return r.restaurantOrderRepo.Create(ctx, o)
}

func (r RestaurantOrderUseCaseImpl) UpdateOrderStatus(ctx context.Context, id int64, o models.RestaurantOrder) (models.RestaurantOrder, error) {
	updatedOrder, err := r.restaurantOrderRepo.Update(ctx, id, o)
	if err != nil {
		return models.RestaurantOrder{}, fmt.Errorf("failed to update order: %v, err: %v \n", id, err)
	}
	r.PublishUpdateOrderStatus(ctx, updatedOrder)
	return updatedOrder, nil
}

func (r RestaurantOrderUseCaseImpl) PublishUpdateOrderStatus(ctx context.Context, o models.RestaurantOrder) {
	protoOrder := pb.OrderStatus{OrderId: o.OrderId, Status: o.Status}
	data, err := proto.Marshal(&protoOrder)
	if err != nil {
		log.Printf("failed to marshal order, got an err: %v", err)
		return
	}

	var msgId string
	if v, ok := ctx.Value("correlation-id").(string); ok {
		msgId = v
	}
	r.messageBus.PublishAsync(ctx, "orderApproved", &pubsub.Message{
		Data:       data,
		Attributes: map[string]string{"correlation-id": msgId, "service": "restaurants", "host": "localhost"},
	})

}

func NewRestaurantOrderUseCase(messageBus messaging.MessageService, restaurantOrderRepo interfaces.RestaurantOrderRepo, restaurantRepo interfaces.RestaurantRepo, menuItemRepo interfaces.MenuItemRepo) interfaces.RestaurantOrderUseCase {

	return RestaurantOrderUseCaseImpl{
		messageBus:          messageBus,
		restaurantOrderRepo: restaurantOrderRepo,
		restaurantRepo:      restaurantRepo,
		menuItemsRepo:       menuItemRepo,
	}
}
