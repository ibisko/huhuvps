package file

import (
	"mime"
	"os"
	"path/filepath"
	"time"
)

type Entry struct {
	Name        string     `json:"name"`
	IsDir       bool       `json:"is_dir"`
	Size        int64      `json:"size"`
	Mode        string     `json:"mode"`
	ContentType string     `json:"content_type"`
	Owner       string     `json:"owner"`
	Group       string     `json:"group"`
	ModTime     time.Time  `json:"mod_time"`
	CreatedTime *time.Time `json:"created_time"`
}

// List 返回 dir 下第 skip 个起的最多 take 个文件和文件夹（按文件名排序），以及条目总数。
func List(dir string, skip, take int) (int, []Entry, error) {
	dirEntries, err := os.ReadDir(dir)
	if err != nil {
		return 0, nil, err
	}

	total := len(dirEntries)
	start := min(skip, total)
	end := start + min(take, total-start)
	entries := make([]Entry, 0, end-start)
	for _, dirEntry := range dirEntries[start:end] {
		info, err := dirEntry.Info()
		if err != nil {
			continue
		}
		owner, group := ownerGroup(info)
		contentType := ""
		if !dirEntry.IsDir() {
			contentType = mime.TypeByExtension(filepath.Ext(dirEntry.Name()))
		}
		entries = append(entries, Entry{
			Name:        dirEntry.Name(),
			IsDir:       dirEntry.IsDir(),
			Size:        info.Size(),
			Mode:        info.Mode().String(),
			ContentType: contentType,
			Owner:       owner,
			Group:       group,
			ModTime:     info.ModTime(),
			CreatedTime: birthTime(filepath.Join(dir, dirEntry.Name()), info),
		})
	}
	return total, entries, nil
}
