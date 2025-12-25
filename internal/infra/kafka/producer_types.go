package kafka

import (
	"fmt"

	"github.com/IBM/sarama"
)

// AlbumProducer wraps sarama.SyncProducer for album service with topic binding
// This allows Wire to distinguish between different producers and ensures type safety
type AlbumProducer struct {
	Producer sarama.SyncProducer
	Topic    string // Bound topic: "album-created", "album-updated", etc.
}

// SendMessage sends a message to the bound topic
func (p *AlbumProducer) SendMessage(key string, value []byte) error {
	_, _, err := p.Producer.SendMessage(&sarama.ProducerMessage{
		Topic: p.Topic,
		Key:   sarama.StringEncoder(key),
		Value: sarama.ByteEncoder(value),
	})
	if err != nil {
		return fmt.Errorf("failed to send message to topic %s: %w", p.Topic, err)
	}
	return nil
}

// OrderProducer wraps sarama.SyncProducer for order service with topic binding
type OrderProducer struct {
	Producer sarama.SyncProducer
	Topic    string
}

// SendMessage sends a message to the bound topic
func (p *OrderProducer) SendMessage(key string, value []byte) error {
	_, _, err := p.Producer.SendMessage(&sarama.ProducerMessage{
		Topic: p.Topic,
		Key:   sarama.StringEncoder(key),
		Value: sarama.ByteEncoder(value),
	})
	if err != nil {
		return fmt.Errorf("failed to send message to topic %s: %w", p.Topic, err)
	}
	return nil
}

// NotificationProducer wraps sarama.SyncProducer for notification service with topic binding
type NotificationProducer struct {
	Producer sarama.SyncProducer
	Topic    string
}

// SendMessage sends a message to the bound topic
func (p *NotificationProducer) SendMessage(key string, value []byte) error {
	_, _, err := p.Producer.SendMessage(&sarama.ProducerMessage{
		Topic: p.Topic,
		Key:   sarama.StringEncoder(key),
		Value: sarama.ByteEncoder(value),
	})
	if err != nil {
		return fmt.Errorf("failed to send message to topic %s: %w", p.Topic, err)
	}
	return nil
}

