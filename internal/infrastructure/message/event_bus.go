package message

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/rs/zerolog"
	"github.com/searchx/searchx/internal/application/event"
)

// KafkaEventBus implements event.EventBus using Kafka
type KafkaEventBus struct {
	producer  *KafkaProducer
	consumers map[event.EventType]*KafkaConsumer
	handlers  map[event.EventType][]event.EventHandler
	log       zerolog.Logger
}

// NewKafkaEventBus creates a new Kafka-based event bus
func NewKafkaEventBus(producer *KafkaProducer, log zerolog.Logger) *KafkaEventBus {
	return &KafkaEventBus{
		producer:  producer,
		consumers: make(map[event.EventType]*KafkaConsumer),
		handlers:  make(map[event.EventType][]event.EventHandler),
		log:       log.With().Str("component", "event_bus").Logger(),
	}
}

// Publish publishes an event to Kafka
func (bus *KafkaEventBus) Publish(ctx context.Context, evt *event.Event) error {
	bus.log.Info().
		Str("event_id", evt.ID).
		Str("event_type", string(evt.Type)).
		Msg("Publishing event")

	topic := bus.getTopicForEvent(evt.Type)
	key := evt.ID

	return bus.producer.Publish(ctx, topic, key, evt)
}

// Subscribe subscribes a handler to an event type
func (bus *KafkaEventBus) Subscribe(eventType event.EventType, handler event.EventHandler) error {
	bus.log.Info().
		Str("event_type", string(eventType)).
		Msg("Subscribing handler")

	bus.handlers[eventType] = append(bus.handlers[eventType], handler)
	return nil
}

// StartConsumers starts Kafka consumers for all subscribed event types
func (bus *KafkaEventBus) StartConsumers(ctx context.Context, brokers []string, groupID string) error {
	// Group event types by topic
	topicHandlers := make(map[string][]event.EventType)
	for eventType := range bus.handlers {
		topic := bus.getTopicForEvent(eventType)
		topicHandlers[topic] = append(topicHandlers[topic], eventType)
	}

	// Start one consumer per topic
	for topic, eventTypes := range topicHandlers {
		consumer := NewKafkaConsumer(brokers, topic, groupID, bus.log)

		handler := func(ctx context.Context, key, value []byte) error {
			var evt event.Event
			if err := json.Unmarshal(value, &evt); err != nil {
				bus.log.Error().Err(err).Msg("Failed to unmarshal event")
				return fmt.Errorf("failed to unmarshal event: %w", err)
			}

			bus.log.Info().
				Str("event_id", evt.ID).
				Str("event_type", string(evt.Type)).
				Msg("Received event from Kafka")

			// Dispatch to registered handlers
			handlers := bus.handlers[evt.Type]
			for _, h := range handlers {
				if err := h.Handle(ctx, &evt); err != nil {
					bus.log.Error().
						Err(err).
						Str("event_type", string(evt.Type)).
						Msg("Handler failed to process event")
					// Continue with other handlers even if one fails
				}
			}

			return nil
		}

		go func(topic string) {
			bus.log.Info().Str("topic", topic).Msg("Starting Kafka consumer")
			if err := consumer.Consume(ctx, handler); err != nil {
				if err != context.Canceled {
					bus.log.Error().Err(err).Str("topic", topic).Msg("Consumer stopped with error")
				}
			}
		}(topic)

		bus.consumers[eventTypes[0]] = consumer
	}

	return nil
}

// Close closes all producers and consumers
func (bus *KafkaEventBus) Close() error {
	bus.log.Info().Msg("Closing event bus")

	if err := bus.producer.Close(); err != nil {
		bus.log.Error().Err(err).Msg("Failed to close producer")
	}

	for _, consumer := range bus.consumers {
		if err := consumer.Close(); err != nil {
			bus.log.Error().Err(err).Msg("Failed to close consumer")
		}
	}

	return nil
}

// getTopicForEvent maps event types to Kafka topics
func (bus *KafkaEventBus) getTopicForEvent(eventType event.EventType) string {
	switch {
	case eventType == event.EventContentCreated ||
		eventType == event.EventContentUpdated ||
		eventType == event.EventContentDeleted ||
		eventType == event.EventContentPublished:
		return TopicContentEvents

	case eventType == event.EventUserRegistered ||
		eventType == event.EventUserLoggedIn:
		return TopicUserEvents

	case eventType == event.EventSearchPerformed ||
		eventType == event.EventSearchClicked:
		return TopicSearchEvents

	case eventType == event.EventDocumentUploaded ||
		eventType == event.EventCrawlStarted ||
		eventType == event.EventCrawlCompleted:
		return TopicIndexEvents

	default:
		return TopicAnalyticsEvents
	}
}

// NewEvent creates a new event with auto-generated ID and timestamp
func NewEvent(eventType event.EventType, payload interface{}) (*event.Event, error) {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal event payload: %w", err)
	}

	return &event.Event{
		ID:      fmt.Sprintf("%s-%d", eventType, time.Now().UnixNano()),
		Type:    eventType,
		Payload: payloadBytes,
		Time:    time.Now().UnixMilli(),
	}, nil
}