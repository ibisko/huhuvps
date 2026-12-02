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

	fileApi := api.Group("/fs")
	fileApi.POST("/list", FsList)
	fileApi.GET("/view", FsView)
	fileApi.POST("/upload", FsUpload)
	fileApi.POST("/delete", FsDelete)
	fileApi.POST("/write", FsWrite)
	fileApi.POST("/rename", FsRename)
	fileApi.POST("/mkdir", FsMkdir)
	fileApi.POST("/move", FsMove)
	fileApi.POST("/copy", FsCopy)

	return g
}
