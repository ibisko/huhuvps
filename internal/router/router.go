package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Setup() *gin.Engine {
	g := gin.New()

	g.Use(gin.Logger())
	g.Use(gin.Recovery())

	api := g.Group("/api/v1")

	api.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"msg": "hello world",
		})
	})

	return g
}
