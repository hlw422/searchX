package message

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/rs/zerolog"
)

// KafkaConfig represents Kafka configuration
type KafkaConfig struct {
	Brokers []string `yaml:"brokers"`
	GroupID string   `yaml:"group_id"`
}

// KafkaProducer represents a Kafka producer
type KafkaProducer struct {
	writer *kafka.Writer
	log    zerolog.Logger
	mu     sync.RWMutex
}

// NewKafkaProducer creates a new Kafka producer
func NewKafkaProducer(brokers []string, log zerolog.Logger) *KafkaProducer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
		Async:        false,
		BatchTimeout: 10 * time.Millisecond,
	}

	return &KafkaProducer{
		writer: writer,
		log:    log.With().Str("component", "kafka_producer").Logger(),
	}
}

// Publish publishes a message to a Kafka topic
func (p *KafkaProducer) Publish(ctx context.Context, topic string, key string, value interface{}) error {
	p.log.Debug().
		Str("topic", topic).
		Str("key", key).
		Msg("Publishing message")

	// Serialize value to JSON
	jsonValue, err := json.Marshal(value)
	if err != nil {
		p.log.Error().Err(err).Msg("Failed to marshal message")
		return err
	}

	msg := kafka.Message{
		Topic: topic,
		Key:   []byte(key),
		Value: jsonValue,
		Time:  time.Now(),
	}

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		p.log.Error().Err(err).Str("topic", topic).Msg("Failed to publish message")
		return err
	}

	p.log.Debug().
		Str("topic", topic).
		Str("key", key).
		Msg("Message published successfully")

	return nil
}

// PublishBatch publishes multiple messages to a Kafka topic
func (p *KafkaProducer) PublishBatch(ctx context.Context, topic string, messages []interface{}) error {
	p.log.Debug().
		Str("topic", topic).
		Int("count", len(messages)).
		Msg("Publishing batch messages")

	kafkaMessages := make([]kafka.Message, 0, len(messages))
	for i, msg := range messages {
		jsonValue, err := json.Marshal(msg)
		if err != nil {
			p.log.Error().Err(err).Int("index", i).Msg("Failed to marshal message")
			continue
		}

		kafkaMessages = append(kafkaMessages, kafka.Message{
			Topic: topic,
			Value: jsonValue,
			Time:  time.Now(),
		})
	}

	if err := p.writer.WriteMessages(ctx, kafkaMessages...); err != nil {
		p.log.Error().Err(err).Str("topic", topic).Msg("Failed to publish batch messages")
		return err
	}

	return nil
}

// Close closes the Kafka producer
func (p *KafkaProducer) Close() error {
	p.log.Info().Msg("Closing Kafka producer")
	return p.writer.Close()
}

// KafkaConsumer represents a Kafka consumer
type KafkaConsumer struct {
	reader *kafka.Reader
	log    zerolog.Logger
}

// NewKafkaConsumer creates a new Kafka consumer
func NewKafkaConsumer(brokers []string, topic, groupID string, log zerolog.Logger) *KafkaConsumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		Topic:          topic,
		GroupID:        groupID,
		MinBytes:       10e3, // 10KB
		MaxBytes:       10e6, // 10MB
		MaxWait:        100 * time.Millisecond,
		StartOffset:    kafka.LastOffset,
		CommitInterval: time.Second,
	})

	return &KafkaConsumer{
		reader: reader,
		log: log.With().
			Str("component", "kafka_consumer").
			Str("topic", topic).
			Str("group_id", groupID).
			Logger(),
	}
}

// MessageHandler defines the function signature for message handling
type MessageHandler func(ctx context.Context, key, value []byte) error

// Consume starts consuming messages from the Kafka topic
func (c *KafkaConsumer) Consume(ctx context.Context, handler MessageHandler) error {
	c.log.Info().Msg("Starting to consume messages")

	for {
		select {
		case <-ctx.Done():
			c.log.Info().Msg("Stopping consumer")
			return ctx.Err()
		default:
			msg, err := c.reader.ReadMessage(ctx)
			if err != nil {
				if err == context.Canceled {
					return nil
				}
				c.log.Error().Err(err).Msg("Failed to read message")
				continue
			}

			c.log.Debug().
				Str("topic", msg.Topic).
				Int64("offset", msg.Offset).
				Int("partition", msg.Partition).
				Msg("Received message")

			if err := handler(ctx, msg.Key, msg.Value); err != nil {
				c.log.Error().Err(err).Msg("Failed to handle message")
				// In production, consider sending to dead letter queue
				continue
			}
		}
	}
}

// Close closes the Kafka consumer
func (c *KafkaConsumer) Close() error {
	c.log.Info().Msg("Closing Kafka consumer")
	return c.reader.Close()
}

// Topic constants for SearchX events
const (
	TopicContentEvents = "searchx.content.events"
	TopicUserEvents    = "searchx.user.events"
	TopicSearchEvents  = "searchx.search.events"
	TopicIndexEvents   = "searchx.index.events"
	TopicAnalyticsEvents = "searchx.analytics.events"
)