package kafka

import (
	"fmt"

	"go_project_layout/internal/config"

	"github.com/IBM/sarama"
)

type ProducerOptions struct {
	Acks        *int
	Retries     *int
	Compression sarama.CompressionCodec
}

func buildProducerConfig(cfg config.KafkaConfig, opts *ProducerOptions) *sarama.Config {
	saramaConfig := sarama.NewConfig()

	saramaConfig.Producer.Return.Successes = true
	saramaConfig.Producer.Return.Errors = true

	var acks int
	if opts != nil && opts.Acks != nil {
		acks = *opts.Acks
	} else if cfg.ProducerAcks != 0 {
		acks = cfg.ProducerAcks
	} else {
		acks = -1 // WaitForAll
	}
	saramaConfig.Producer.RequiredAcks = sarama.RequiredAcks(acks)

	if opts != nil && opts.Retries != nil {
		saramaConfig.Producer.Retry.Max = *opts.Retries
	} else if cfg.ProducerRetries > 0 {
		saramaConfig.Producer.Retry.Max = cfg.ProducerRetries
	} else {
		saramaConfig.Producer.Retry.Max = 3
	}

	if opts != nil && opts.Compression != 0 {
		saramaConfig.Producer.Compression = opts.Compression
	} else {
		saramaConfig.Producer.Compression = sarama.CompressionSnappy
	}

	saramaConfig.Producer.Idempotent = true
	saramaConfig.Net.MaxOpenRequests = 1

	return saramaConfig
}

func NewKafkaProducer(cfg config.KafkaConfig, opts *ProducerOptions) (sarama.SyncProducer, error) {
	if len(cfg.Brokers) == 0 {
		return nil, fmt.Errorf("kafka brokers are required")
	}

	saramaConfig := buildProducerConfig(cfg, opts)

	producer, err := sarama.NewSyncProducer(cfg.Brokers, saramaConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create kafka producer: %w", err)
	}

	return producer, nil
}

func buildConsumerConfig(cfg config.KafkaConfig) *sarama.Config {
	saramaConfig := sarama.NewConfig()

	saramaConfig.Consumer.Group.Rebalance.Strategy = sarama.NewBalanceStrategyRoundRobin()
	saramaConfig.Consumer.Group.Rebalance.Timeout = 60 * 1000000000 // 60 seconds

	if cfg.ConsumerOffset == OffsetEarliest {
		saramaConfig.Consumer.Offsets.Initial = sarama.OffsetOldest
	} else {
		saramaConfig.Consumer.Offsets.Initial = sarama.OffsetNewest
	}

	saramaConfig.Consumer.Offsets.AutoCommit.Enable = cfg.ConsumerAutoCommit
	if cfg.ConsumerAutoCommit {
		saramaConfig.Consumer.Offsets.AutoCommit.Interval = 1 * 1000000000 // 1 second
	}

	saramaConfig.Consumer.Return.Errors = true
	saramaConfig.Version = sarama.V2_8_0_0

	return saramaConfig
}

func NewKafkaConsumer(cfg config.KafkaConfig) (sarama.ConsumerGroup, error) {
	if len(cfg.Brokers) == 0 {
		return nil, fmt.Errorf("kafka brokers are required")
	}

	if cfg.ConsumerGroup == "" {
		return nil, fmt.Errorf("kafka consumer group is required")
	}

	saramaConfig := buildConsumerConfig(cfg)

	consumer, err := sarama.NewConsumerGroup(cfg.Brokers, cfg.ConsumerGroup, saramaConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create kafka consumer group: %w", err)
	}

	return consumer, nil
}

func NewAlbumProducer(cfg config.KafkaConfig, topic string) (*AlbumProducer, error) {
	if topic == "" {
		return nil, fmt.Errorf("topic is required for album producer")
	}

	acks := 1
	opts := &ProducerOptions{
		Acks: &acks,
	}

	producer, err := NewKafkaProducer(cfg, opts)
	if err != nil {
		return nil, err
	}

	return &AlbumProducer{
		Producer: producer,
		Topic:    topic,
	}, nil
}
