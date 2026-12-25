package file

import (
	"errors"
	"os"
	"strings"
)

// ReplaceReq 是替换文本的请求。
type ReplaceReq struct {
	Path string `json:"path" abs:""`
	Old  string `json:"old"`
	New  string `json:"new"`
}

// ReplaceResp 是替换文本的响应：文件路径和替换的次数。
type ReplaceResp struct {
	Path  string `json:"path"`
	Count int    `json:"count"`
}

// ReplaceText 把 req.Path 文本文件内容里的 old 全部替换为 new，返回替换的次数；文件里没有 old 时不改动文件。
// req.Old 为空，或 req.Path 不是文本文件（按后缀和内容判断，同 List 的 content_type）时返回错误，不改动文件。
func ReplaceText(req ReplaceReq) (ReplaceResp, error) {
	if req.Old == "" {
		return ReplaceResp{}, errors.New("old is required")
	}
	info, err := stat(req.Path)
	if err != nil {
		return ReplaceResp{}, err
	}
	if !isText(mimeType(req.Path, info)) {
		return ReplaceResp{}, errors.New("not a text file")
	}
	data, err := os.ReadFile(req.Path)
	if err != nil {
		return ReplaceResp{}, err
	}
	content := string(data)
	count := strings.Count(content, req.Old)
	if count > 0 {
		err = os.WriteFile(req.Path, []byte(strings.ReplaceAll(content, req.Old, req.New)), 0o644)
	}
	return ReplaceResp{Path: req.Path, Count: count}, err
}
