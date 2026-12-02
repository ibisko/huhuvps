package router

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Setup 创建路由；token 非空时要求请求头 Authorization: Bearer <token>，为空时不鉴权。
func Setup(token string) *gin.Engine {
	g := gin.New()

	g.Use(gin.Logger())
	g.Use(gin.Recovery())

	api := g.Group("/api/v1", func(ctx *gin.Context) {
		header, want := ctx.GetHeader("Authorization"), "Bearer "+token
		if token != "" && subtle.ConstantTimeCompare([]byte(header), []byte(want)) != 1 {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		ctx.Next()
	})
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
