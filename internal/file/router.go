// Package file 提供文件和目录的读写接口：每个操作是一个带类型的函数，Router 把它们组成路由子树。
package file

import (
	"mime/multipart"

	"github.com/ibisko/huhuvps/internal/procedure"
)

// Path 是只带一个路径的类型，多个接口用它做请求或响应。
type Path struct {
	Path string `json:"path" form:"path" abs:""`
}

// PathTargetReq 是带源路径和目标路径的请求，move、copy 共用。
type PathTargetReq struct {
	Path   string `json:"path" abs:""`
	Target string `json:"target" abs:""`
}

// UploadReq 是上传请求：保存目录和文件。
type UploadReq struct {
	Path string                `json:"path" form:"path" abs:""`
	File *multipart.FileHeader `json:"file" form:"file"`
}

// Router 是文件模块的路由子树，挂在 MainRouterTree 的 fs 下。
var Router = procedure.Tree{
	"list":    procedure.Post(List),
	"view":    procedure.Download(View),
	"upload":  procedure.Post(Upload),
	"delete":  procedure.Post(Delete),
	"write":   procedure.Post(WriteText),
	"rename":  procedure.Post(Rename),
	"mkdir":   procedure.Post(Mkdir),
	"move":    procedure.Post(Move),
	"copy":    procedure.Post(Copy),
	"chown":   procedure.Post(Chown),
	"replace": procedure.Post(ReplaceText),
}
