package file

import "os"

// WriteReq 是写文本文件的请求。
type WriteReq struct {
	Path    string `json:"path" abs:""`
	Content string `json:"content"`
}

// WriteText 把 req.Content 写入 req.Path，文件不存在时创建，已存在时覆盖原内容。
func WriteText(req WriteReq) (Path, error) {
	return Path{req.Path}, os.WriteFile(req.Path, []byte(req.Content), 0o644)
}
