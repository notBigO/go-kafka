package main

import (
	"github.com/gin-gonic/gin"
	"github.com/varunpanyam/wf-collect-client/collect"
)

func main() {
	r := gin.Default()

	r.POST("/api/v1/collect", collect.Collect)
	r.GET("/api/v1/build/:build_id", func(ctx *gin.Context) {})

	r.Run(":3000")
}
