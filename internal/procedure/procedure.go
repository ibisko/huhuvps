// Package procedure 把带类型的实现函数声明成路由（Post、Download），再把路由树挂到 gin 上（Mount）。
package procedure

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"unicode"

	"github.com/gin-gonic/gin"
)

// Tree 是路由树：key 是路径名（camelCase），值是子树或一条路由。
type Tree map[string]Node

// Node 是路由树的节点：Tree 或 Route。
type Node interface{ isNode() }

func (Tree) isNode()  {}
func (Route) isNode() {}

// Route 是一条路由：方法、请求与响应类型，以及处理函数。
type Route struct {
	Method    string
	Req, Resp reflect.Type
	Handler   gin.HandlerFunc
}

// MethodDownload 是自定义的接口方法：请求实际是 GET，响应是文件流，TS 里 _method 为 download、_func 返回 Response。
const MethodDownload = "download"

// Post 声明一个 POST 接口：h 是实现函数，收到解析好的请求，返回的 Resp 写成 JSON。
func Post[Req, Resp any](h func(Req) (Resp, error)) Route {
	return route(http.MethodPost, reflect.TypeFor[Req](), reflect.TypeFor[Resp](), func(ctx *gin.Context) error {
		req, err := bind[Req](ctx)
		if err != nil {
			return err
		}
		resp, err := h(req)
		if err == nil {
			ctx.JSON(http.StatusOK, resp)
		}
		return err
	})
}

// Download 声明一个下载接口：请求是 GET，参数走 query，响应由 h 自己写。
func Download[Req any](h func(*gin.Context, Req) error) Route {
	return route(MethodDownload, reflect.TypeFor[Req](), reflect.TypeFor[[]byte](), func(ctx *gin.Context) error {
		req, err := bind[Req](ctx)
		if err != nil {
			return err
		}
		return h(ctx, req)
	})
}

// route 把 run 包成 Route；run 返回 error 时响应 400 {"error": ...}。
func route(method string, req, resp reflect.Type, run func(*gin.Context) error) Route {
	return Route{
		Method: method,
		Req:    req,
		Resp:   resp,
		Handler: func(ctx *gin.Context) {
			if err := run(ctx); err != nil {
				ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			}
		},
	}
}

// bind 解析请求：JSON、multipart、query 由 gin 按 Method 和 Content-Type 区分，GET 和 multipart 的字段名看 form tag。
// 带 abs tag 的路径字段（只能是 string）会展开开头的 ~，不是绝对路径时返回 "<字段> must be an absolute path"。
func bind[Req any](ctx *gin.Context) (Req, error) {
	var req Req
	if err := ctx.ShouldBind(&req); err != nil {
		return req, err
	}
	v := reflect.ValueOf(&req).Elem()
	for i := range v.NumField() {
		f := v.Type().Field(i)
		if _, ok := f.Tag.Lookup("abs"); !ok {
			continue
		}
		field := v.Field(i)
		path, ok := abs(field.String())
		if !ok {
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			return req, errors.New(name + " must be an absolute path")
		}
		field.SetString(path)
	}
	return req, nil
}

// method 返回实际的 HTTP 方法：下载接口是 GET。
func (r Route) method() string {
	if r.Method == MethodDownload {
		return http.MethodGet
	}
	return r.Method
}

// Mount 把路由树挂到 r 上：子树挂到 r 的 /key 下，叶子按方法注册为 r 的 /key；节点为 nil 时 panic。
func Mount(r *gin.RouterGroup, t Tree) {
	for k, n := range t {
		switch n := n.(type) {
		case Tree:
			Mount(r.Group("/"+kebab(k)), n)
		case Route:
			r.Handle(n.method(), "/"+kebab(k), n.Handler)
		default:
			panic("procedure: node '" + k + "' must be Tree or Route")
		}
	}
}

// abs 返回把开头的 ~ 展开为当前用户 home 目录后的 path，以及它是否为绝对路径。
func abs(path string) (string, bool) {
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return path, false
		}
		path = filepath.Join(home, strings.TrimPrefix(path, "~"))
	}
	return path, filepath.IsAbs(path)
}

// kebab 把 camelCase 的路径名转成 URL 里的一段，规则同 tsrouter 的 toKebabCase：小写字母或数字后面的大写字母前加 -，再全部转小写。
func kebab(s string) string {
	var b strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) && i > 0 && (unicode.IsLower(rune(s[i-1])) || unicode.IsDigit(rune(s[i-1]))) {
			b.WriteByte('-')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}
