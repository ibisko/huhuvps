package file

import (
	"errors"
	"os"
	"strings"
)

// ReplaceText 把 path 文本文件内容里的 old 全部替换为 new，返回替换的次数；文件里没有 old 时不改动文件。
// path 不是文本文件（按后缀和内容判断，同 List 的 content_type）时返回错误，不改动文件。
func ReplaceText(path, old, new string) (int, error) {
	info, err := Stat(path)
	if err != nil {
		return 0, err
	}
	if !isText(mimeType(path, info)) {
		return 0, errors.New("not a text file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	content := string(data)
	count := strings.Count(content, old)
	if count > 0 {
		err = os.WriteFile(path, []byte(strings.ReplaceAll(content, old, new)), 0644)
	}
	return count, err
}
