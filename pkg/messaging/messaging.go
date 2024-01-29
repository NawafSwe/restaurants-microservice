package messaging

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"cloud.google.com/go/pubsub"
	"google.golang.org/grpc/status"
)

type MessageSender interface {
	PublishAsync(ctx context.Context, topicId string, msg *pubsub.Message)
}
type MessageService interface {
	MessageSender
	CreateSub(id string, topic *pubsub.Topic)
	CreateTopic(topic string) *pubsub.Topic
	GetSubscription(ctx context.Context, id string) (*pubsub.Subscription, error)
	CreateTopicWithSchema(topic string, tc pubsub.TopicConfig)
	GetTopic(ctx context.Context, topicId string) (*pubsub.Topic, error)
}
type MessageServiceImpl struct {
	C *pubsub.Client
}

func New(ctx context.Context, projectId string) MessageService {
	// we need a longed lived context to maintain client connection, using withCancel or timeout will cause unauthorized error, because the context going to be cancelled
	c, err := pubsub.NewClient(ctx, projectId)
	if err != nil {
		log.Fatalf("failed to obtain a pubsub client for project: %v, err: %v\n", projectId, err)
	}
	return MessageServiceImpl{C: c}
}

func (m MessageServiceImpl) CreateSub(subId string, t *pubsub.Topic) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sub, err := m.C.CreateSubscription(ctx, subId, pubsub.SubscriptionConfig{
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

func (m MessageServiceImpl) CreateTopic(topic string) *pubsub.Topic {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	t := m.C.Topic(topic)
	if val, _ := t.Exists(ctx); !val {
		_, err := m.C.CreateTopic(ctx, topic)
		if err != nil {
			log.Fatalf("failed to create topic: %v, err: %v\n", topic, err)
		}
		log.Printf("topic created successfully")
	} else {
		log.Printf("topic %v already exist\n", topic)
	}
	return t
}

func (m MessageServiceImpl) CreateTopicWithSchema(topic string, tc pubsub.TopicConfig) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*100)
	defer cancel()

	c, _ := pubsub.NewClient(context.Background(), os.Getenv("GOOGLE_PROJECT_ID"))

	t := c.Topic(topic)
	if val, _ := t.Exists(context.Background()); !val {
		_, err := m.C.CreateTopicWithConfig(ctx, topic, &tc)
		if err != nil {
			log.Fatalf("failed to create topic: %v, err: %v\n", topic, err)
		}
		log.Printf("topic created with schema successfully")
	} else {
		log.Printf("topic %v already exist\n", topic)
	}
}

func (m MessageServiceImpl) RetrieveTopic(topicId string) (*pubsub.Topic, error) {
	ctx, cancel := context.WithCancel(context.Background())

	defer cancel()
	t := m.C.Topic(topicId)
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
func (m MessageServiceImpl) GetTopic(ctx context.Context, topicId string) (*pubsub.Topic, error) {
	t := m.C.Topic(topicId)

	if b, err := t.Exists(ctx); err != nil {
		return nil, fmt.Errorf("failed to get topic: %v, err: %w", topicId, err)
	} else if !b {
		return nil, fmt.Errorf("failed to get topic: %v, it is not found", topicId)
	}
	return t, nil
}
func (m MessageServiceImpl) GetSubscription(ctx context.Context, id string) (*pubsub.Subscription, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*3)
	defer cancel()
	s := m.C.Subscription(id)
	if b, err := s.Exists(ctx); err != nil {
		return nil, fmt.Errorf("failed to get subscription, err: %w", err)
	} else if !b {
		return nil, fmt.Errorf("subscription:%v not found", id)
	}
	return s, nil
}

func (m MessageServiceImpl) PublishAsync(ctx context.Context, topicId string, msg *pubsub.Message) {

	t, err := m.GetTopic(ctx, topicId)
	if err != nil {
		log.Printf("failed to get topic %s, err: %v", topicId, err)
		return
	}

	topicCtx := context.WithValue(context.Background(), "topicId", topicId)
	msgCtx := context.WithValue(topicCtx, "messageId", msg.ID)
	ctx, cancel := context.WithTimeout(msgCtx, 3*time.Second)
	publishResult := t.Publish(ctx, msg)
	go func() {
		defer cancel()
		if srvId, err := publishResult.Get(ctx); err != nil {
			log.Printf("failed to publish message with id %v, err: %v, srvId: %v", msg.ID, err, srvId)
			return
		}
	}()

}
