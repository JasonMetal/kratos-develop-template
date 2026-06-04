package data

import (
	stdlog "log"

	"github.com/JasonMetal/kratos-develop-template/internal/conf"

	"github.com/IBM/sarama"
	"github.com/go-kratos/kratos/v2/log"
)

// PublishErrorHandler is invoked when a Kafka publish fails (gin bootstrap.SetAsyncErrorHandler parity).
type PublishErrorHandler func(topic string, err error)

// KafkaProducer wraps sync producer and consumer settings for query APIs.
type KafkaProducer struct {
	producer        sarama.SyncProducer
	brokers         []string
	consumerCfg     *sarama.Config
	log             *log.Helper
	onPublishError  PublishErrorHandler
}

// NewKafkaProducer creates a new Kafka sync producer.
func NewKafkaProducer(c *conf.Data, logger log.Logger) (*KafkaProducer, error) {
	kc := c.Kafka
	if kc == nil || !kc.Enabled {
		stdlog.Println("[data/kafka] skipped (enabled=false)")
		return nil, nil
	}

	config := sarama.NewConfig()
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Return.Successes = true
	config.Producer.Partitioner = sarama.NewRoundRobinPartitioner

	// SASL Authentication
	if kc.Username != "" && kc.Password != "" {
		config.Net.SASL.Enable = true
		config.Net.SASL.User = kc.Username
		config.Net.SASL.Password = kc.Password
		switch kc.Algorithm {
		case "SCRAM-SHA-256":
			config.Net.SASL.SCRAMClientGeneratorFunc = func() sarama.SCRAMClient {
				return &XDGSCRAMClient{HashGeneratorFcn: SHA256}
			}
			config.Net.SASL.Mechanism = sarama.SASLTypeSCRAMSHA256
		case "SCRAM-SHA-512":
			config.Net.SASL.SCRAMClientGeneratorFunc = func() sarama.SCRAMClient {
				return &XDGSCRAMClient{HashGeneratorFcn: SHA512}
			}
			config.Net.SASL.Mechanism = sarama.SASLTypeSCRAMSHA512
		default:
			config.Net.SASL.Mechanism = sarama.SASLTypePlaintext
		}
	}

	producer, err := sarama.NewSyncProducer(kc.Brokers, config)
	if err != nil {
		return nil, err
	}

	consumerCfg := sarama.NewConfig()
	consumerCfg.Version = config.Version
	consumerCfg.Net = config.Net
	consumerCfg.Consumer.Return.Errors = true
	consumerCfg.Consumer.Offsets.Initial = sarama.OffsetOldest

	stdlog.Printf("[data/kafka] kafka producer connected (brokers=%v)", kc.Brokers)

	var helper *log.Helper
	if logger != nil {
		helper = log.NewHelper(logger)
	}
	kp := &KafkaProducer{
		producer:    producer,
		brokers:     kc.Brokers,
		consumerCfg: consumerCfg,
		log:         helper,
	}
	kp.SetPublishErrorHandler(func(topic string, err error) {
		if helper != nil {
			helper.Errorf("Kafka publish failed topic=%s err=%v", topic, err)
		} else {
			stdlog.Printf("Kafka publish failed topic=%s err=%v", topic, err)
		}
	})
	return kp, nil
}

// SetPublishErrorHandler registers a callback for publish failures.
func (p *KafkaProducer) SetPublishErrorHandler(h PublishErrorHandler) {
	if p != nil {
		p.onPublishError = h
	}
}

func (p *KafkaProducer) logPublishError(topic string, err error) {
	if p == nil || err == nil {
		return
	}
	if p.onPublishError != nil {
		p.onPublishError(topic, err)
		return
	}
	if p.log != nil {
		p.log.Errorf("Kafka publish failed topic=%s err=%v", topic, err)
		return
	}
	stdlog.Printf("Kafka publish failed topic=%s err=%v", topic, err)
}

// SendMessage sends a message to the specified topic.
func (p *KafkaProducer) SendMessage(topic, key string, value []byte) (partition int32, offset int64, err error) {
	msg := &sarama.ProducerMessage{
		Topic: topic,
		Key:   sarama.StringEncoder(key),
		Value: sarama.ByteEncoder(value),
	}
	partition, offset, err = p.producer.SendMessage(msg)
	if err != nil {
		p.logPublishError(topic, err)
	}
	return partition, offset, err
}

// SendMessages sends multiple messages to the specified topic.
func (p *KafkaProducer) SendMessages(topic string, messages []KafkaMessage) error {
	msgs := make([]*sarama.ProducerMessage, len(messages))
	for i, m := range messages {
		msgs[i] = &sarama.ProducerMessage{
			Topic: topic,
			Key:   sarama.StringEncoder(m.Key),
			Value: sarama.ByteEncoder(m.Value),
		}
	}
	err := p.producer.SendMessages(msgs)
	if err != nil {
		p.logPublishError(topic, err)
	}
	return err
}

// Close closes the producer.
func (p *KafkaProducer) Close() error {
	if p == nil || p.producer == nil {
		return nil
	}
	stdlog.Println("[data/kafka] kafka producer closed")
	return p.producer.Close()
}

// KafkaMessage represents a single Kafka message for sending.
type KafkaMessage struct {
	Key   string
	Value []byte
}
