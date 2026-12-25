package file

import (
	"errors"
	"os"
)

// stat 返回 path 的文件信息，path 不是普通文件（如目录）时返回错误。
func stat(path string) (os.FileInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	return info, nil
}
