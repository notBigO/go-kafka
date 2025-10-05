package collect

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/varunpanyam/wf-collect-client/kafka"
	"github.com/varunpanyam/wf-collect-client/types"
)

func Collect(ctx *gin.Context) {
	var payload types.CollectPayload
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(400, gin.H{"error": "Invalid request payload"})
		return
	}

	buildID := "WF12345"

	buildRequest := types.BuildRequest{
		BuildID: buildID,
		Payload: payload,
	}

	kafkaClient := kafka.GetKafkaClient()
	err := kafkaClient.SendToKafka(buildRequest)
	if err != nil {
		log.Println("Error sending to Kafka:", err)
		ctx.JSON(500, gin.H{"error": "Failed to process build request"})
		return
	}

	ctx.JSON(200, gin.H{
		"build_id": buildID,
		"message":  "Build request received",
	})
}
