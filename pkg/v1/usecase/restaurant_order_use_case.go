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

type RestaurantOrderUseCaseImpl struct {
	pubSub messaging.MessageService
	repo   interfaces.RestaurantOrderRepo
}

func (r RestaurantOrderUseCaseImpl) CreateNewOrder(ctx context.Context, o models.RestaurantOrder) (models.RestaurantOrder, error) {
	// TODO: needs validation, like restaurant id, and items availability, and do these queries in bulk not n+1 query,
	// TODO: Google about optimization for gorm
	return r.repo.Create(ctx, o)
}

func (r RestaurantOrderUseCaseImpl) UpdateOrderStatus(ctx context.Context, id int64, o models.RestaurantOrder) (models.RestaurantOrder, error) {
	updatedOrder, err := r.repo.Update(ctx, id, o)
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
	r.pubSub.PublishAsync(ctx, "orderApproved", &pubsub.Message{
		Data:       data,
		Attributes: map[string]string{"correlation-id": msgId, "service": "restaurants", "host": "localhost"},
	})

}

func NewRestaurantOrderUseCase(pubSub messaging.MessageService, repo interfaces.RestaurantOrderRepo) interfaces.RestaurantOrderUseCase {

	return RestaurantOrderUseCaseImpl{
		pubSub: pubSub,
		repo:   repo,
	}
}
