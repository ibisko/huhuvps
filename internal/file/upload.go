package file

import (
	"io"
	"os"
	"path/filepath"
)

// Save 把 r 的内容保存为 dir 下的 name 文件，文件已存在时不覆盖。
func Save(dir, name string, r io.Reader) error {
	f, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		f.Close()
		os.Remove(f.Name())
		return err
	}
	return f.Close()
}
