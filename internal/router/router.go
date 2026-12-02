package router

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
)

// prefix 是接口的公共前缀，Routes 里记录的路径不含它。
const prefix = "/api/v1"

// Setup 创建路由；token 非空时要求请求头 Authorization: Bearer <token>，为空时不鉴权。
func Setup(token string) *gin.Engine {
	g := gin.New()

	g.Use(gin.Logger())
	g.Use(gin.Recovery())

	api := g.Group(prefix, func(ctx *gin.Context) {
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

	fs := group{api.Group("/fs")}
	fs.POST("/list", FsList)
	fs.GET("/view", FsView)
	fs.POST("/upload", FsUpload)
	fs.POST("/delete", FsDelete)
	fs.POST("/write", FsWrite)
	fs.POST("/rename", FsRename)
	fs.POST("/mkdir", FsMkdir)
	fs.POST("/move", FsMove)
	fs.POST("/copy", FsCopy)
	fs.POST("/chown", FsChown)

	return g
}
