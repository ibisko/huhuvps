package file

import (
	"cmp"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// ListReq 是列目录的请求：目录、起始下标、数量和排序方向。
type ListReq struct {
	Path string `json:"path" abs:""`
	Skip int    `json:"skip"`
	Take int    `json:"take"`
	Asc  bool   `json:"asc,omitempty"`
}

// Entry 是 List 返回的一个文件或文件夹。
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

// ListResp 是列目录的响应：这一页的条目和条目总数。
type ListResp struct {
	Path  string  `json:"path"`
	Skip  int     `json:"skip"`
	Take  int     `json:"take"`
	Total int     `json:"total"`
	Data  []Entry `json:"data"`
}

// List 返回 req.Path 下第 skip 个起的最多 take 个文件和文件夹和条目总数；skip、take 为负时报错。
// 条目按创建时间排序，越晚的越靠前，asc 为 true 时反过来；没有创建时间的排在最后，时间相同的按文件名。
func List(req ListReq) (ListResp, error) {
	if req.Skip < 0 || req.Take < 0 {
		return ListResp{}, errors.New("skip and take must be non-negative")
	}

	dir := req.Path
	dirEntries, err := os.ReadDir(dir)
	if err != nil {
		return ListResp{}, err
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
	if req.Asc {
		order = 1
	}
	slices.SortFunc(items, func(a, b item) int {
		return cmp.Or(compareCreated(a.created, b.created, order), strings.Compare(a.dirEntry.Name(), b.dirEntry.Name()))
	})

	total := len(items)
	start := min(req.Skip, total)
	items = items[start : start+min(req.Take, total-start)]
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
	return ListResp{Path: dir, Skip: req.Skip, Take: req.Take, Total: total, Data: entries}, nil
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
