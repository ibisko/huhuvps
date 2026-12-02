package file

import (
	"os"
	"path/filepath"
)

// Rename 把 path 重命名为同目录下的 name 并返回新路径，目标已存在时会被覆盖。
func Rename(path, name string) (newPath string, err error) {
	newPath = filepath.Join(filepath.Dir(path), name)
	err = os.Rename(path, newPath)
	return
}
