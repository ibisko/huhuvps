package file

import (
	"errors"
	"os"
	"os/user"
	"strconv"
)

// ChownReq 是修改所有者的请求：所有者和所属组，留空的不改。
type ChownReq struct {
	Path  string `json:"path" abs:""`
	Owner string `json:"owner"`
	Group string `json:"group"`
}

// Chown 把 req.Path 的所有者改为用户 req.Owner、所属组改为组 req.Group，留空的不变；两者都留空时报错。
func Chown(req ChownReq) (Path, error) {
	if req.Owner == "" && req.Group == "" {
		return Path{}, errors.New("owner or group is required")
	}
	uid, gid := -1, -1
	if req.Owner != "" {
		u, err := user.Lookup(req.Owner)
		if err != nil {
			return Path{}, err
		}
		if uid, err = strconv.Atoi(u.Uid); err != nil {
			return Path{}, err
		}
	}
	if req.Group != "" {
		g, err := user.LookupGroup(req.Group)
		if err != nil {
			return Path{}, err
		}
		if gid, err = strconv.Atoi(g.Gid); err != nil {
			return Path{}, err
		}
	}
	return Path{req.Path}, os.Chown(req.Path, uid, gid)
}
