package file

import "os"

// Delete 删除 req.Path 指向的文件或目录，目录非空时递归删除。
func Delete(req Path) (Path, error) {
	return req, os.RemoveAll(req.Path)
}
