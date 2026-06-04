package biz

import (
	"context"
	"time"
)

// KafkaMessage represents a Kafka message.
type KafkaMessage struct {
	Topic     string    `json:"topic"`
	Partition int32     `json:"partition"`
	Offset    int64     `json:"offset"`
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	Timestamp time.Time `json:"timestamp"`
}

// TopicInfo represents Kafka topic information.
type TopicInfo struct {
	Topic      string         `json:"topic"`
	Partitions []PartitionInfo `json:"partitions"`
}

// PartitionInfo represents a Kafka partition's state.
type PartitionInfo struct {
	Partition    int32 `json:"partition"`
	OldestOffset int64 `json:"oldest_offset"`
	NewestOffset int64 `json:"newest_offset"`
	MessageCount int64 `json:"message_count"`
}

// Pagination represents pagination info.
type Pagination struct {
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	LastPage int   `json:"last_page"`
}

// FetchMessagesResult represents the result of fetching messages.
type FetchMessagesResult struct {
	Messages   []*KafkaMessage `json:"messages"`
	Topic      string          `json:"topic"`
	Partition  int32           `json:"partition"`
	Pagination Pagination      `json:"pagination"`
}

// KafkaRepo is the interface for Kafka operations.
type KafkaRepo interface {
	// SendMessage sends a single message to a topic.
	SendMessage(ctx context.Context, topic, message string) error
	// SendJSON sends JSON data to a topic.
	SendJSON(ctx context.Context, topic string, data interface{}) error
	// FetchMessages fetches messages from a topic/partition.
	FetchMessages(ctx context.Context, topic string, partition int32, offset int64, limit int) ([]*KafkaMessage, error)
	// GetTopicPartitions gets partition list for a topic.
	GetTopicPartitions(ctx context.Context, topic string) ([]int32, error)
	// GetPartitionOffset gets oldest and newest offsets for a partition.
	GetPartitionOffset(ctx context.Context, topic string, partition int32) (oldest, newest int64, err error)
}

// KafkaUseCase handles business logic for Kafka operations.
type KafkaUseCase struct {
	repo KafkaRepo
}

// NewKafkaUseCase creates a new KafkaUseCase.
func NewKafkaUseCase(repo KafkaRepo) *KafkaUseCase {
	return &KafkaUseCase{repo: repo}
}

// SendMessage sends a message to Kafka.
func (uc *KafkaUseCase) SendMessage(ctx context.Context, topic, message string) error {
	return uc.repo.SendMessage(ctx, topic, message)
}

// SendJSON sends JSON data to Kafka.
func (uc *KafkaUseCase) SendJSON(ctx context.Context, topic string, data interface{}) error {
	return uc.repo.SendJSON(ctx, topic, data)
}

// FetchMessages fetches messages with pagination.
func (uc *KafkaUseCase) FetchMessages(ctx context.Context, topic string, partition int32, offset int64, limit, page int) (*FetchMessagesResult, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if page <= 0 {
		page = 1
	}

	// Calculate offset from page if not provided
	if offset == 0 && page > 1 {
		oldestOffset, _, err := uc.repo.GetPartitionOffset(ctx, topic, partition)
		if err != nil {
			return nil, err
		}
		offset = oldestOffset + int64((page-1)*limit)
	}

	messages, err := uc.repo.FetchMessages(ctx, topic, partition, offset, limit)
	if err != nil {
		return nil, err
	}

	// Get pagination info
	oldestOffset, newestOffset, err := uc.repo.GetPartitionOffset(ctx, topic, partition)
	if err != nil {
		oldestOffset = 0
		newestOffset = 0
	}

	total := newestOffset - oldestOffset
	if total < 0 {
		total = 0
	}

	lastPage := total / int64(limit)
	if total%int64(limit) > 0 {
		lastPage++
	}
	if lastPage < 1 {
		lastPage = 1
	}

	return &FetchMessagesResult{
		Messages:  messages,
		Topic:     topic,
		Partition: partition,
		Pagination: Pagination{
			Total:    total,
			Page:     page,
			LastPage: int(lastPage),
		},
	}, nil
}

// GetTopicInfo retrieves topic information.
func (uc *KafkaUseCase) GetTopicInfo(ctx context.Context, topic string) (*TopicInfo, error) {
	partitions, err := uc.repo.GetTopicPartitions(ctx, topic)
	if err != nil {
		return nil, err
	}

	partitionInfos := make([]PartitionInfo, 0, len(partitions))
	for _, p := range partitions {
		oldest, newest, err := uc.repo.GetPartitionOffset(ctx, topic, p)
		if err != nil {
			continue
		}

		count := newest - oldest
		if count < 0 {
			count = 0
		}

		partitionInfos = append(partitionInfos, PartitionInfo{
			Partition:    p,
			OldestOffset: oldest,
			NewestOffset: newest,
			MessageCount: count,
		})
	}

	return &TopicInfo{
		Topic:      topic,
		Partitions: partitionInfos,
	}, nil
}
