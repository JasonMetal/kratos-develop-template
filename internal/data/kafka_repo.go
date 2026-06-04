package data

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/JasonMetal/kratos-develop-template/internal/biz"
)

type kafkaRepo struct {
	producer *KafkaProducer
}

func NewKafkaRepo(producer *KafkaProducer) biz.KafkaRepo {
	return &kafkaRepo{producer: producer}
}

func (r *kafkaRepo) SendMessage(ctx context.Context, topic, message string) error {
	if r.producer == nil {
		return errInfraDisabled
	}
	_, _, err := r.producer.SendMessage(topic, "default-key", []byte(message))
	return err
}

func (r *kafkaRepo) SendJSON(ctx context.Context, topic string, data interface{}) error {
	if r.producer == nil {
		return errInfraDisabled
	}
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}
	_, _, err = r.producer.SendMessage(topic, "json-key", jsonBytes)
	return err
}

func (r *kafkaRepo) FetchMessages(ctx context.Context, topic string, partition int32, offset int64, limit int) ([]*biz.KafkaMessage, error) {
	if r.producer == nil {
		return nil, errInfraDisabled
	}
	return r.producer.fetchMessages(topic, partition, offset, limit)
}

func (r *kafkaRepo) GetTopicPartitions(ctx context.Context, topic string) ([]int32, error) {
	if r.producer == nil {
		return nil, errInfraDisabled
	}
	return r.producer.getTopicPartitions(topic)
}

func (r *kafkaRepo) GetPartitionOffset(ctx context.Context, topic string, partition int32) (int64, int64, error) {
	if r.producer == nil {
		return 0, 0, errInfraDisabled
	}
	return r.producer.getPartitionOffset(topic, partition)
}
