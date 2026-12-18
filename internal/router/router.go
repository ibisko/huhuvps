package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ibisko/huhuvps/internal/middleware"
)

// prefix 是接口的公共前缀，Routes 里记录的路径不含它。
const prefix = "/api/v1"

// Setup 创建路由；token 非空时开启鉴权，为空时不鉴权。
func Setup(token string) *gin.Engine {
	g := gin.New()

	g.Use(gin.Logger())
	g.Use(gin.Recovery())
	g.Use(middleware.Cors)

	api := g.Group(prefix, middleware.Auth(token))

	api.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"msg": "ok",
		})
	})

	fs := group{api.Group("/fs")}
	fs.POST("/list", FsList)
	fs.DOWNLOAD("/view", FsView)
	fs.POST("/upload", FsUpload)
	fs.POST("/delete", FsDelete)
	fs.POST("/write", FsWrite)
	fs.POST("/rename", FsRename)
	fs.POST("/mkdir", FsMkdir)
	fs.POST("/move", FsMove)
	fs.POST("/copy", FsCopy)
	fs.POST("/chown", FsChown)
	fs.POST("/replace", FsReplace)

	// is ipv6_server
	// is ipv6_client

	return g
}
