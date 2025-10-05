package kafka

import (
	"context"
	"encoding/json"
	"log"
	"sync"

	"github.com/segmentio/kafka-go"
	"github.com/varunpanyam/wf-code-builder/types"
)

type KafkaClient struct {
	Reader *kafka.Reader
	Topic  string
}

func NewKafkaClient(brokers []string, topic string) *KafkaClient {
	return &KafkaClient{
		Topic: topic,
		Reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers: brokers,
			Topic:   topic,
		}),
	}
}

var (
	client *KafkaClient
	once   sync.Once
)

func GetKafkaClient() *KafkaClient {
	once.Do(func() {
		client = NewKafkaClient([]string{"localhost:9092"}, "build_requests")
	})
	return client
}

func (kc *KafkaClient) ConsumeMessages(ctx context.Context, handle func(types.BuildRequest)) {
	for {
		m, err := kc.Reader.ReadMessage(ctx)
		if err != nil {
			log.Println("Error reading message:", err)
			continue
		}

		var req types.BuildRequest
		if err := json.Unmarshal(m.Value, &req); err != nil {
			log.Println("Failed to unmarshal build request:", err)
			continue
		}

		log.Printf("Received build request: %+v\n", req)
		handle(req)
	}
}
