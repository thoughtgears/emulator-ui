package services

import (
	"context"
	"errors"
	"fmt"

	"cloud.google.com/go/pubsub"
	"google.golang.org/api/iterator"
)

type PubSubService struct {
	client *pubsub.Client
	ctx    context.Context
}

func NewPubSubService(ctx context.Context, projectID string) (*PubSubService, error) {
	client, err := pubsub.NewClient(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("error creating pubsub client: %v", err)
	}

	return &PubSubService{
		client: client,
		ctx:    ctx,
	}, nil
}

func (s *PubSubService) Close() error {
	return s.client.Close()
}

func (s *PubSubService) ListTopics(ctx context.Context) ([]string, error) {
	var topics []string
	it := s.client.Topics(ctx)
	for {
		topic, err := it.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error fetching next topic: %v", err)
		}

		topics = append(topics, topic.ID())
	}
	return topics, nil
}

func (s *PubSubService) CreateTopic(ctx context.Context, topicID string) error {
	_, err := s.client.CreateTopic(ctx, topicID)

	return err
}

func (s *PubSubService) DeleteTopic(ctx context.Context, topicID string) error {
	topic := s.client.Topic(topicID)
	return topic.Delete(ctx)
}

func (s *PubSubService) CreateSubscription(ctx context.Context, subID, topicID string) error {
	topic := s.client.Topic(topicID)
	_, err := s.client.CreateSubscription(ctx, subID, pubsub.SubscriptionConfig{Topic: topic})

	return err
}

func (s *PubSubService) ListSubscriptions(ctx context.Context) ([]*pubsub.SubscriptionConfig, error) {
	var subs []*pubsub.SubscriptionConfig
	it := s.client.Subscriptions(ctx)
	for {
		sub, err := it.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error fetching next subscription: %w", err)
		}
		cfg, err := sub.Config(ctx)
		if err != nil {
			return nil, fmt.Errorf("error fetching subscription config for %s: %w", sub.ID(), err)
		}
		subs = append(subs, &cfg)
	}

	return subs, nil
}

func (s *PubSubService) DeleteSubscription(ctx context.Context, subID string) error {
	sub := s.client.Subscription(subID)

	return sub.Delete(ctx)
}
