package file

import (
	"mime"
	"net/http"
	"path/filepath"
)

// View 以内联方式返回 path 处的文件，浏览器能显示的类型直接显示，不能显示的则下载。
// Content-Type 由 http.ServeFile 按扩展名设置，扩展名无法识别时按文件内容嗅探。
func View(w http.ResponseWriter, r *http.Request, path string) {
	w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": filepath.Base(path)}))
	http.ServeFile(w, r, path)
}
