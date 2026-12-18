package file

import (
	"cmp"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

// List 返回 dir 的绝对路径（开头的 ~ 展开为 home 目录），以及 dir 下第 skip 个起的最多 take 个文件和文件夹和条目总数。
// 条目按创建时间排序，越晚的越靠前，asc 传 true 时反过来（可以不传）；没有创建时间的排在最后，时间相同的按文件名。
func List(dir string, skip, take int, asc ...bool) (string, int, []Entry, error) {
	Abs(&dir)
	dirEntries, err := os.ReadDir(dir)
	if err != nil {
		return "", 0, nil, err
	}

	// owner 和 content_type 要查用户、读文件，比较慢，所以先排序分页，只算这一页的。
	type item struct {
		dirEntry fs.DirEntry
		info     os.FileInfo
		created  *time.Time
	}
	items := make([]item, 0, len(dirEntries))
	for _, dirEntry := range dirEntries {
		info, err := dirEntry.Info()
		if err != nil {
			continue
		}
		items = append(items, item{dirEntry, info, birthTime(filepath.Join(dir, dirEntry.Name()), info)})
	}

	order := -1
	if len(asc) > 0 && asc[0] {
		order = 1
	}
	slices.SortFunc(items, func(a, b item) int {
		return cmp.Or(compareCreated(a.created, b.created, order), strings.Compare(a.dirEntry.Name(), b.dirEntry.Name()))
	})

	total := len(items)
	start := min(skip, total)
	items = items[start : start+min(take, total-start)]
	entries := make([]Entry, 0, len(items))
	for _, it := range items {
		dirEntry, info := it.dirEntry, it.info
		path := filepath.Join(dir, dirEntry.Name())
		owner, group := ownerGroup(info)
		contentType := ""
		if !dirEntry.IsDir() {
			contentType = mimeType(path, info)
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
			CreatedTime: it.created,
		})
	}
	return dir, total, entries, nil
}

// compareCreated 比较创建时间：没有创建时间的排在后面，时间相同返回 0；order 为 -1 时新的排在前面。
func compareCreated(a, b *time.Time, order int) int {
	switch {
	case a == nil && b != nil:
		return 1
	case a != nil && b == nil:
		return -1
	case a != nil:
		return a.Compare(*b) * order
	}
	return 0
}
