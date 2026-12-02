package file

import "os"

// WriteText 把 content 写入 path，文件不存在时创建，已存在时覆盖原内容。
func WriteText(path, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}
