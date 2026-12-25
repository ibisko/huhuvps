package file

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Copy 把 req.Path（文件或目录）复制到 req.Target，保留权限；target 已存在时自动改名为 name (1)、name (2)…，不会覆盖。
func Copy(req PathTargetReq) (Path, error) {
	path, target := req.Path, req.Target
	if _, err := os.Lstat(target); err == nil {
		target = uniquePath(target)
	}
	if strings.HasPrefix(filepath.Clean(target)+"/", filepath.Clean(path)+"/") {
		return Path{}, fmt.Errorf("cannot copy %s into itself", path)
	}
	err := filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		dst := filepath.Join(target, strings.TrimPrefix(p, path))
		if d.IsDir() {
			return os.MkdirAll(dst, info.Mode().Perm())
		}
		return copyFile(p, dst, info.Mode().Perm())
	})
	return Path{target}, err
}

// uniquePath 在 target 的同目录下找一个不存在的路径，依次尝试 name (1)、name (2)…
func uniquePath(target string) string {
	ext := filepath.Ext(target)
	base := strings.TrimSuffix(target, ext)
	for i := 1; ; i++ {
		p := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if _, err := os.Lstat(p); err != nil {
			return p
		}
	}
}

// copyFile 把 src 的内容复制到 dst。
func copyFile(src, dst string, perm os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
