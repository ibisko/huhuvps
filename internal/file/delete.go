package file

import "os"

// Delete 删除 path 指向的文件或目录，目录非空时递归删除。
func Delete(path string) error {
	return os.RemoveAll(path)
}
