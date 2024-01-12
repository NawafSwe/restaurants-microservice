package messaging

import (
	"context"
	"fmt"
	interfaces "github.com/nawafswe/warehouse-service/pkg/v1"
	pb "github.com/nawafswe/warehouse-service/proto"
	"google.golang.org/protobuf/proto"
	"log"
	"os"
	"time"

	"cloud.google.com/go/pubsub"
	"google.golang.org/grpc/status"
)

type PUBSUB struct {
	C *pubsub.Client
}

func New(projectId string) PUBSUB {
	// we need a longed lived context to maintain client connection, using withCancel or timeout will cause unauthorized error, because the context going to be cancelled
	c, err := pubsub.NewClient(context.Background(), projectId)
	if err != nil {
		log.Fatalf("failed to obtain a pubsub client for project: %v, err: %v\n", projectId, err)
	}
	return PUBSUB{C: c}
}

func (p PUBSUB) CreateSub(subId string, t *pubsub.Topic) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sub, err := p.C.CreateSubscription(ctx, subId, pubsub.SubscriptionConfig{
		Topic: t,
	})

	if err != nil {
		if e, ok := status.FromError(err); !ok {
			log.Fatalf("failed to create subscription: %v, err: %v\n", subId, err)
		} else {
			log.Printf("rpc error, err: %v", e)
			return
		}
	}

	log.Printf("Created a subscription with exactly once delivery enabled: %v\n", sub)

}

func (p PUBSUB) CreateTopic(topic string) *pubsub.Topic {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	t := p.C.Topic(topic)
	if val, _ := t.Exists(ctx); !val {
		_, err := p.C.CreateTopic(ctx, topic)
		if err != nil {
			log.Fatalf("failed to create topic: %v, err: %v\n", topic, err)
		}
		log.Printf("topic created successfully")
	} else {
		log.Printf("topic %v already exist\n", topic)
	}
	return t
}

func (p PUBSUB) CreateTopicWithSchema(topic string, tc pubsub.TopicConfig) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*100)
	defer cancel()

	c, _ := pubsub.NewClient(context.Background(), os.Getenv("GOOGLE_PROJECT_ID"))

	t := c.Topic(topic)
	if val, _ := t.Exists(context.Background()); !val {
		_, err := p.C.CreateTopicWithConfig(ctx, topic, &tc)
		if err != nil {
			log.Fatalf("failed to create topic: %v, err: %v\n", topic, err)
		}
		log.Printf("topic created with schema successfully")
	} else {
		log.Printf("topic %v already exist\n", topic)
	}
}

func (p PUBSUB) RetrieveTopic(topicId string) (*pubsub.Topic, error) {
	ctx, cancel := context.WithCancel(context.Background())

	defer cancel()
	t := p.C.Topic(topicId)
	log.Println(t.String())
	b, err := t.Exists(ctx)
	log.Println(b)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve topic: %v , err: %v", topicId, err)
	} else if !b {
		return nil, fmt.Errorf("topic %v is not found in your project, please create it if you are going to maintain it", topicId)
	}

	return t, nil
}
func (p PUBSUB) GetTopic(ctx context.Context, topicId string) (*pubsub.Topic, error) {
	t := p.C.Topic(topicId)

	if b, err := t.Exists(ctx); err != nil {
		return nil, fmt.Errorf("failed to get topic: %v, err: %w", topicId, err)
	} else if !b {
		return nil, fmt.Errorf("failed to get topic: %v, it is not found", topicId)
	}
	return t, nil
}

// TODO: Move this into the use case to be considered as geographic saga + segregate messaging logic, like purly accessing p.C

func (p PUBSUB) ReserveStockForOrderHandler(ctx context.Context, subId string, useCase interfaces.ItemsUseCase) {
	// building context from parent
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	itemStockReservedTopic, err := p.GetTopic(ctx, "itemStockReserved")
	if err != nil {
		log.Fatalf(err.Error())
	}
	itemOutOfStockTopic, err := p.GetTopic(ctx, "itemOutOfStock")
	if err != nil {
		log.Fatalf(err.Error())
	}
	s := p.C.Subscription(subId)
	if b, err := s.Exists(ctx); err != nil {
		log.Printf("failed to get subscriber: %v, err: %v\n", subId, err)
	} else if !b {
		log.Printf("subscriber with id: %v is not found\n", subId)
	} else {
		log.Printf("Awaiting for messages for subId: %v\n", subId)
		err := s.Receive(ctx, func(_ context.Context, msg *pubsub.Message) {
			var order pb.Order
			err := proto.Unmarshal(msg.Data, &order)
			if err != nil {
				log.Printf("error ocurred while converting message to order message, err: %v\n", err)
				msg.Nack()
				return
			}
			log.Printf("order ---> %v\n", &order)
			// execute use case to reserve item stock, passing items or sku
			// update order status if succeed
			log.Printf("Message received from subscriber: %v, msgId: %v\n, handling stocks...", subId, msg.ID)
			// checking the type of the error, if out of stock, then ack
			if err := useCase.HandleOrderCreatedEvent(&order); err != nil {
				log.Printf("failed to handle order created event and reserve stocks, err: %v\n", err)
				data, err := proto.Marshal(&pb.OrderStatus{OrderId: order.OrderId, Status: "Rejected"})
				if err != nil {
					log.Printf("faild to marshal order status message, err: %v\n", err)
				}
				itemOutOfStockTopic.Publish(ctx, &pubsub.Message{
					Data: data,
				})
			} else {
				log.Printf("order approved, all items can be supplied for order: %v \n", order.OrderId)
				data, err := proto.Marshal(&pb.OrderStatus{OrderId: order.OrderId, Status: "Approved"})
				if err != nil {
					log.Printf("faild to marshal order status message, err: %v\n", err)
				}
				itemStockReservedTopic.Publish(ctx,
					&pubsub.Message{
						Data: data,
					})
			}
			msg.Ack()

		})
		if err != nil {
			// this will cancel the go routine
			log.Printf("failed to receive messages on sub: %v, err: %v\n", subId, err)
			return
		}
	}
}
