package router

import (
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
)

// Route 是一条路由及其请求、响应类型。
type Route struct {
	Method, Path string
	Req, Resp    reflect.Type
}

// Routes 是 Setup 注册的路由，路径不含 prefix，供 tsrouter 反射生成 TS 类型。
var Routes []Route

// handler 是标了请求、响应类型的 gin 处理函数。
type handler struct {
	gin.HandlerFunc
	req, resp reflect.Type
}

// typed 给 gin 处理函数 h 标上请求、响应类型。
func typed[Req, Resp any](h gin.HandlerFunc) handler {
	return handler{h, reflect.TypeFor[Req](), reflect.TypeFor[Resp]()}
}

// MethodDownload 是自定义的接口方法：请求实际是 GET，响应是文件流，TS 里 _method 为 download、_func 返回 Response。
const MethodDownload = "download"

// group 包一层 gin 分组，注册 handler 时把路由记入 Routes。
type group struct{ r *gin.RouterGroup }

// handle 注册路由；下载接口按 GET 处理，Routes 里记的仍是 download。
func (g group) handle(method, path string, h handler) {
	httpMethod := method
	if method == MethodDownload {
		httpMethod = http.MethodGet
	}
	g.r.Handle(httpMethod, path, h.HandlerFunc)
	Routes = append(Routes, Route{method, strings.TrimPrefix(g.r.BasePath(), prefix) + path, h.req, h.resp})
}

func (g group) GET(path string, h handler)      { g.handle(http.MethodGet, path, h) }
func (g group) POST(path string, h handler)     { g.handle(http.MethodPost, path, h) }
func (g group) DOWNLOAD(path string, h handler) { g.handle(MethodDownload, path, h) }
