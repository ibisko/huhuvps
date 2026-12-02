package file

import "os"

// Mkdir 创建目录 path，父目录不存在或 path 已存在时报错。
func Mkdir(path string) error {
	return os.Mkdir(path, 0755)
}
