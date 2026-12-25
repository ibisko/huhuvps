package file

import (
	"errors"
	"os"
	"path/filepath"
)

// RenameReq 是重命名的请求：原路径和新文件名。
type RenameReq struct {
	Path string `json:"path" abs:""`
	Name string `json:"name"`
}

// Rename 把 req.Path 重命名为同目录下的 req.Name 并返回新路径，目标已存在时会被覆盖；req.Name 为空时报错。
func Rename(req RenameReq) (Path, error) {
	if req.Name == "" {
		return Path{}, errors.New("name is required")
	}
	newPath := filepath.Join(filepath.Dir(req.Path), req.Name)
	return Path{newPath}, os.Rename(req.Path, newPath)
}
