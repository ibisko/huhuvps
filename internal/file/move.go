package file

import "os"

// Move 把 req.Path 移动到 req.Target，target 已存在时会被覆盖。
func Move(req PathTargetReq) (Path, error) {
	return Path{req.Target}, os.Rename(req.Path, req.Target)
}
