package file

import (
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// mimeType 返回 path 的 MIME 类型，而不只看后缀：普通文件会读开头 512 字节，后缀和内容性质一致（都是文本或都是二进制）时
// 用后缀这个更具体的类型（如 text/html、application/json），否则以内容为准，文本返回 text/plain。
// 特殊文件（符号链接、管道等）和读不了的文件只按后缀。
func mimeType(path string, info os.FileInfo) string {
	byExt, _, _ := mime.ParseMediaType(mime.TypeByExtension(filepath.Ext(path)))
	if !info.Mode().IsRegular() {
		return byExt
	}
	f, err := os.Open(path)
	if err != nil {
		return byExt
	}
	defer f.Close()
	head, err := io.ReadAll(io.LimitReader(f, 512))
	if err != nil {
		return byExt
	}
	byContent, _, _ := mime.ParseMediaType(http.DetectContentType(head))
	switch {
	case byExt != "" && byExt != "application/octet-stream" && isText(byExt) == isText(byContent):
		return byExt
	case isText(byContent):
		return "text/plain"
	}
	return byContent
}

// isText 判断 t 是否为文本类类型：text/*，以及 json、xml 这类内容本质是文本的。
func isText(t string) bool {
	return strings.HasPrefix(t, "text/") || strings.HasSuffix(t, "json") || strings.HasSuffix(t, "xml")
}
