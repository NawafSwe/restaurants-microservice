package messaging

import (
	"context"
	"log"
	"os"
	"time"

	"cloud.google.com/go/pubsub"
	"google.golang.org/grpc/status"
)

type PUBSUB struct {
}

func (p PUBSUB) createSub(subId string, t *pubsub.Topic) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()
	client, err := pubsub.NewClient(ctx, os.Getenv("GOOGLE_PROJECT_ID"))
	// close client when exiting from this function
	if err != nil {
		log.Fatalf("failed to get google client while trying to create sub, err: %v\n", err)
	}
	defer client.Close()

	sub, err := client.CreateSubscription(ctx, subId, pubsub.SubscriptionConfig{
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

func (p PUBSUB) CreateTopic(topic string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	client, err := pubsub.NewClient(ctx, os.Getenv("GOOGLE_PROJECT_ID"))
	if err != nil {
		log.Fatalf("error occurred while obtaining a google pubsub client, err: %v \n", err)
	}
	defer client.Close()

	t := client.Topic(topic)
	if val, _ := t.Exists(context.Background()); !val {
		_, err := client.CreateTopic(context.Background(), topic)
		if err != nil {
			log.Fatalf("failed to create topic: %v, err: %v\n", topic, err)
		}
		log.Printf("topic created successfully")
	} else {
		log.Printf("topic %v already exist\n", topic)
	}

}

func (p PUBSUB) CreateTopicWithSchema(topic string, tc pubsub.TopicConfig) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	client, err := pubsub.NewClient(ctx, os.Getenv("GOOGLE_PROJECT_ID"))
	if err != nil {

		log.Fatalf("failed to obtain google pubsub client to create topic with schema, err: %v\n", err)
	}
	defer client.Close()
	t := client.Topic(topic)
	if val, _ := t.Exists(context.Background()); !val {
		_, err := client.CreateTopicWithConfig(context.Background(), topic, &tc)
		if err != nil {
			log.Fatalf("failed to create topic: %v, err: %v\n", topic, err)
		}
		log.Printf("topic created with schema successfully")
	} else {
		log.Printf("topic %v already exist\n", topic)
	}
}
