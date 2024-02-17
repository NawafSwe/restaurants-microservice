package saga

import (
	"cloud.google.com/go/pubsub"
	"context"
	"fmt"
	"github.com/nawafswe/restaurants-service/contextWrapper"
	"github.com/nawafswe/restaurants-service/internal/models"
	"github.com/nawafswe/restaurants-service/pkg/logger"
	"github.com/nawafswe/restaurants-service/pkg/messaging"
	interfaces "github.com/nawafswe/restaurants-service/pkg/v1"
	"github.com/nawafswe/restaurants-service/pkg/v1/translator"
	pb "github.com/nawafswe/restaurants-service/proto"
	"google.golang.org/protobuf/proto"
	"gopkg.in/DataDog/dd-trace-go.v1/ddtrace/tracer"
	"log"
	"os"
	"strconv"
	"time"
)

type RestaurantOrderSagaImpl struct {
	messageBus             messaging.MessageService
	restaurantOrderUseCase interfaces.RestaurantOrderUseCase
	l                      logger.Logger
}

func NewRestaurantOrderSaga(messageBus messaging.MessageService, useCase interfaces.RestaurantOrderUseCase, l logger.Logger) interfaces.RestaurantOrderSaga {
	return RestaurantOrderSagaImpl{
		messageBus:             messageBus,
		restaurantOrderUseCase: useCase,
		l:                      l,
	}
}

// ReceiveNewOrdersHandler
// a function will handle incoming customer orders and will notify the restaurant about new orders
func (r RestaurantOrderSagaImpl) ReceiveNewOrdersHandler(ctx context.Context) {
	subId := "createOrderRequest"
	processName := "ReceiveNewOrdersHandler"
	r.l.Info(map[string]any{
		"process": processName,
		"time":    time.Now(),
		"subId":   subId,
	}, "Listing for incoming orders")
	s, err := r.messageBus.GetSubscription(ctx, subId)
	if err != nil {
		r.l.Error(map[string]any{
			"Error": fmt.Sprintf("failed in ReceiveNewOrdersHandler, err: %v", err.Error()),
			"time":  time.Now(),
		}, "")
		return
	}
	err = s.Receive(ctx, func(contextOperation context.Context, msg *pubsub.Message) {
		msgId := msg.Attributes["correlation-id"]
		// doing this has no effect ...
		var spanOpts []tracer.StartSpanOption
		// bit-size 64 because it is unsigned int of 64
		if spanId, err := strconv.ParseUint(msg.Attributes["spanId"], 10, 64); err == nil {
			r.l.Info(map[string]any{"processedSpan": spanId}, "")
			spanOpts = append(spanOpts, tracer.WithSpanID(spanId))
		}
		s, _ := tracer.StartSpanFromContext(ctx, processName, spanOpts...)
		defer s.Finish()
		start := time.Now()
		log.Printf("========= Received message with id %v =========\n", msgId)
		contextOperation = contextWrapper.WithCorrelationId(context.Background(), msgId)
		var order pb.Order
		if err := proto.Unmarshal(msg.Data, &order); err != nil {
			log.Printf("failed to unmarshal msg: %v, due to err: %v", msgId, err)
			msg.Nack()
			return
		}
		r.l.Info(map[string]any{
			"process":        processName,
			"context":        fmt.Sprintf("Handling ReceiveNewOrdersHandler for orderId: %v, corrleation-id: %v", order.OrderId, msgId),
			"correlation-id": msgId,
			"spanId":         msg.Attributes["spanId"],
			"service":        os.Getenv("SERVICE_NAME"),
			"time":           time.Since(start),
		}, "Processing incoming order")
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

		r.l.Info(map[string]any{
			"process":        processName,
			"context":        fmt.Sprintf("restaurantId: %v approved the incoming order %v succesfully", o.RestaurantId, o.OrderId),
			"correlation-id": msgId,
			"service":        os.Getenv("SERVICE_NAME"),
			"time":           time.Since(start),
		}, "Order processed")
		msg.Ack()
	})
	if err != nil {
		log.Printf("encountered unhandled error while receiving messages on sub: %v, err: %v\n", subId, err)
		return
	}
}
