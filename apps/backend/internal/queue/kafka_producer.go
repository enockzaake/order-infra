package queue

import (
	"context"

	"github.com/segmentio/kafka-go"
)

const topicOrderEvents = "order-events"

type KafkaEventLogger struct {
	writer *kafka.Writer
}

func NewKafkaEventLogger(brokers []string) *KafkaEventLogger {
	return &KafkaEventLogger{
		writer: &kafka.Writer{
			Addr:     kafka.TCP(brokers...),
			Topic:    topicOrderEvents,
			Balancer: &kafka.LeastBytes{},
		},
	}
}

func (k *KafkaEventLogger) LogEvent(ctx context.Context, eventType string, payload []byte) error {
	return k.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(eventType),
		Value: payload,
	})
}

func (k *KafkaEventLogger) Close() error {
	return k.writer.Close()
}
