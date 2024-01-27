package saga

import (
	"cloud.google.com/go/pubsub"
	"context"
	"github.com/nawafswe/restaurants-service/contextWrapper"
	"github.com/nawafswe/restaurants-service/internal/models"
	"github.com/nawafswe/restaurants-service/pkg/messaging"
	interfaces "github.com/nawafswe/restaurants-service/pkg/v1"
	"github.com/nawafswe/restaurants-service/pkg/v1/translator"
	pb "github.com/nawafswe/restaurants-service/proto"
	"google.golang.org/protobuf/proto"
	"log"
)

type RestaurantOrderSagaImpl struct {
	messageBus             messaging.MessageService
	restaurantOrderUseCase interfaces.RestaurantOrderUseCase
}

func NewRestaurantOrderSaga(messageBus messaging.MessageService, useCase interfaces.RestaurantOrderUseCase) interfaces.RestaurantOrderSaga {
	return RestaurantOrderSagaImpl{
		messageBus:             messageBus,
		restaurantOrderUseCase: useCase,
	}
}

// ReceiveNewOrdersHandler
// a function will handle incoming customer orders and will notify the restaurant about new orders
func (r RestaurantOrderSagaImpl) ReceiveNewOrdersHandler(ctx context.Context) {
	subId := "createOrderRequest"
	s, err := r.messageBus.GetSubscription(ctx, subId)
	if err != nil {
		log.Printf("failed in ReceiveNewOrdersHandler, err: %v\n", err)
		return
	}
	log.Printf("========= Receiving new Messages for %v =========\n", subId)
	err = s.Receive(ctx, func(contextOperation context.Context, msg *pubsub.Message) {
		msgId := msg.Attributes["correlation-id"]
		log.Printf("========= Received message with id %v =========\n", msgId)
		contextOperation = contextWrapper.WithCorrelationId(context.Background(), msgId)
		var order pb.Order
		if err := proto.Unmarshal(msg.Data, &order); err != nil {
			log.Printf("failed to unmarshal msg: %v, due to err: %v", msgId, err)
			msg.Nack()
			return
		}
		o, err := r.restaurantOrderUseCase.CreateNewOrder(contextOperation, translator.ToDomainRestaurantOrder(&order))
		if err != nil {
			log.Printf("failed to create order for restaurant with id %v, due to the following err %v\n", order.RestaurantId, err)
			msg.Nack()
			return
		}
		log.Printf("order created successfully with id %v , awaiting restaurant approval\n", o.ID)
		// for simplicity, I will approve the order
		if _, err := r.restaurantOrderUseCase.UpdateOrderStatus(contextOperation, int64(o.ID), models.RestaurantOrder{RestaurantId: o.RestaurantId, Status: "Approved"}); err != nil {
			log.Printf("failed to approve order with id %v, err: %v\n", o.ID, err)
			msg.Nack()
			return
		}
		log.Printf("order created successfully with id %v , and restaurant approved\n", o.ID)
		msg.Ack()
	})
	if err != nil {
		log.Printf("encountered unhandled error while receiving messages on sub: %v, err: %v\n", subId, err)
		return
	}
}
