package queue

import "context"

type EventLogger interface {
	LogEvent(ctx context.Context, eventType string, payload []byte) error
}

type NoopEventLogger struct{}

func (n *NoopEventLogger) LogEvent(ctx context.Context, eventType string, payload []byte) error {
	return nil
}
