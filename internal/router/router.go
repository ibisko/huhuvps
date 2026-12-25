// Package router 把各模块的路由子树汇成 MainRouterTree，并创建带中间件的 gin 引擎。
package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ibisko/huhuvps/internal/file"
	"github.com/ibisko/huhuvps/internal/middleware"
	"github.com/ibisko/huhuvps/internal/procedure"
)

// prefix 是接口的公共前缀。
const prefix = "/api/v1"

// Kind 是构建类型：服务端或客户端。
type Kind string

// Server、Client 是两种构建类型。
const (
	Server Kind = "server"
	Client Kind = "client"
)

// MainRouterTree 是全部接口的路由树，各模块的子树拼在这里；tsrouter 按它生成 TS 类型。
var MainRouterTree = procedure.Tree{
	"fs": file.Router,
}

// Setup 创建路由，kind 是构建类型；token 非空时开启鉴权，为空时不鉴权。
func Setup(token string, kind Kind) *gin.Engine {
	g := gin.New()

	g.Use(gin.Logger())
	g.Use(gin.Recovery())
	g.Use(middleware.CORS)

	api := g.Group(prefix, middleware.Auth(token))

	api.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"msg": "ok",
		})
	})

	procedure.Mount(api, MainRouterTree)

	// TODO: IPv6 相关的部分按 kind 区分 server 和 client，设计见 ipv6 包的包注释。

	return g
}
