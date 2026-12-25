package file

import (
	"mime"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// View 以内联方式返回 req.Path 处的文件，浏览器能显示的类型直接显示，不能显示的则下载；req.Path 不是普通文件时返回错误。
// Content-Type 由 http.ServeFile 按扩展名设置，扩展名无法识别时按文件内容嗅探。
func View(ctx *gin.Context, req Path) error {
	if _, err := stat(req.Path); err != nil {
		return err
	}
	ctx.Header("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": filepath.Base(req.Path)}))
	http.ServeFile(ctx.Writer, ctx.Request, req.Path)
	return nil
}
