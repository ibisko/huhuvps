package file

import "os"

// Move 把 path 移动到 target，target 已存在时会被覆盖。
func Move(path, target string) error {
	return os.Rename(path, target)
}
