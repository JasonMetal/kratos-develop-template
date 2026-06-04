package data

import (
	"fmt"
	"log"
	"time"

	"github.com/JasonMetal/kratos-develop-template/internal/biz"

	"github.com/IBM/sarama"
)

func (p *KafkaProducer) fetchMessages(topic string, partition int32, offset int64, limit int) ([]*biz.KafkaMessage, error) {
	if p == nil {
		return nil, errInfraDisabled
	}
	if limit <= 0 || limit > 100 {
		return nil, fmt.Errorf("limit must be between 1 and 100")
	}

	client, err := sarama.NewClient(p.brokers, p.consumerCfg)
	if err != nil {
		return nil, fmt.Errorf("create kafka client: %w", err)
	}
	defer client.Close()

	consumer, err := sarama.NewConsumer(p.brokers, p.consumerCfg)
	if err != nil {
		return nil, fmt.Errorf("create consumer: %w", err)
	}
	defer consumer.Close()

	partitions, err := consumer.Partitions(topic)
	if err != nil {
		return nil, fmt.Errorf("list partitions: %w", err)
	}
	if partition < 0 && len(partitions) > 0 {
		partition = partitions[0]
	}

	newestOffset, err := client.GetOffset(topic, partition, sarama.OffsetNewest)
	if err != nil {
		return nil, fmt.Errorf("get newest offset: %w", err)
	}
	if offset >= newestOffset {
		return []*biz.KafkaMessage{}, nil
	}

	available := newestOffset - offset
	if int64(limit) > available {
		limit = int(available)
	}
	if limit <= 0 {
		return []*biz.KafkaMessage{}, nil
	}

	partitionConsumer, err := consumer.ConsumePartition(topic, partition, offset)
	if err != nil {
		return nil, fmt.Errorf("consume partition: %w", err)
	}
	defer partitionConsumer.Close()

	messages := make([]*biz.KafkaMessage, 0, limit)
	totalTimeout := time.After(3 * time.Second)
	idleTimeout := time.NewTimer(300 * time.Millisecond)
	defer idleTimeout.Stop()

	for len(messages) < limit {
		select {
		case msg := <-partitionConsumer.Messages():
			if msg == nil {
				continue
			}
			messages = append(messages, &biz.KafkaMessage{
				Topic:     msg.Topic,
				Partition: msg.Partition,
				Offset:    msg.Offset,
				Key:       string(msg.Key),
				Value:     string(msg.Value),
				Timestamp: msg.Timestamp,
			})
			if !idleTimeout.Stop() {
				select {
				case <-idleTimeout.C:
				default:
				}
			}
			idleTimeout.Reset(300 * time.Millisecond)
		case err := <-partitionConsumer.Errors():
			if err != nil {
				log.Printf("[data/kafka] consume error: %v", err)
			}
		case <-idleTimeout.C:
			if len(messages) > 0 {
				return messages, nil
			}
			idleTimeout.Reset(300 * time.Millisecond)
		case <-totalTimeout:
			return messages, nil
		}
	}
	return messages, nil
}

func (p *KafkaProducer) getTopicPartitions(topic string) ([]int32, error) {
	if p == nil {
		return nil, errInfraDisabled
	}
	consumer, err := sarama.NewConsumer(p.brokers, p.consumerCfg)
	if err != nil {
		return nil, err
	}
	defer consumer.Close()
	return consumer.Partitions(topic)
}

func (p *KafkaProducer) getPartitionOffset(topic string, partition int32) (oldest, newest int64, err error) {
	if p == nil {
		return 0, 0, errInfraDisabled
	}
	client, err := sarama.NewClient(p.brokers, p.consumerCfg)
	if err != nil {
		return 0, 0, err
	}
	defer client.Close()

	oldest, err = client.GetOffset(topic, partition, sarama.OffsetOldest)
	if err != nil {
		return 0, 0, err
	}
	newest, err = client.GetOffset(topic, partition, sarama.OffsetNewest)
	if err != nil {
		return 0, 0, err
	}
	return oldest, newest, nil
}
