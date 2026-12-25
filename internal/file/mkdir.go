package file

import "os"

// Mkdir 创建目录 req.Path，父目录不存在或 req.Path 已存在时报错。
func Mkdir(req Path) (Path, error) {
	return req, os.Mkdir(req.Path, 0o755)
}
