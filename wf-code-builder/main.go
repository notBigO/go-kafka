package main

import (
	"context"
	"log"

	"github.com/varunpanyam/wf-code-builder/builder"
	"github.com/varunpanyam/wf-code-builder/kafka"
)

func main() {
	ctx := context.Background()
	kafkaClient := kafka.GetKafkaClient()

	log.Println("Builder is listening for build requests...")

	kafkaClient.ConsumeMessages(ctx, builder.HandleBuld)
}
