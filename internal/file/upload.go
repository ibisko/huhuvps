package file

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

// Upload 把 req.File 保存为 req.Path 下的同名文件，文件已存在时不覆盖，返回文件路径；没有文件时报错。
func Upload(req UploadReq) (Path, error) {
	if req.File == nil {
		return Path{}, errors.New("file is required")
	}
	src, err := req.File.Open()
	if err != nil {
		return Path{}, err
	}
	defer src.Close()
	name := filepath.Base(req.File.Filename)
	return Path{filepath.Join(req.Path, name)}, save(req.Path, name, src)
}

// save 把 r 的内容保存为 dir 下的 name 文件，文件已存在时不覆盖。
func save(dir, name string, r io.Reader) error {
	f, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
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
