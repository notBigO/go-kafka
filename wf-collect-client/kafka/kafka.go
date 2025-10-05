package kafka

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/varunpanyam/wf-collect-client/types"
)

type KafkaClient struct {
	Writer *kafka.Writer
	Topic  string
}

var (
	client *KafkaClient
	once   sync.Once
)

func NewKafkaClient(brokers []string, topic string) *KafkaClient {
	return &KafkaClient{
		Topic: topic,
		Writer: kafka.NewWriter(kafka.WriterConfig{
			Brokers: brokers,
			Topic:   topic,
		}),
	}
}

func GetKafkaClient() *KafkaClient {
	once.Do(func() {
		client = NewKafkaClient([]string{"localhost:9092"}, "build_requests")
	})
	return client
}

func (kc *KafkaClient) SendToKafka(msg types.BuildRequest) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	message := kafka.Message{
		Key:   []byte(msg.BuildID),
		Value: data,
		Time:  time.Now(),
	}

	return kc.Writer.WriteMessages(context.Background(), message)
}

func (kc *KafkaClient) Close() error {
	return kc.Writer.Close()
}
