package file

import (
	"os"
	"path/filepath"
	"strings"
)

// Abs 把 *path 开头的 ~ 展开为当前用户的 home 目录，并返回它是否为绝对路径。
func Abs(path *string) bool {
	if *path == "~" || strings.HasPrefix(*path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return false
		}
		*path = filepath.Join(home, strings.TrimPrefix(*path, "~"))
	}
	return filepath.IsAbs(*path)
}
