package router

import (
	"mime/multipart"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/ibisko/huhuvps/internal/file"
)

type FsListReq struct {
	Path string `json:"path"`
	Skip int    `json:"skip"`
	Take int    `json:"take"`
	Asc  bool   `json:"asc,omitempty"`
}

type FsListResp struct {
	Path  string       `json:"path"`
	Skip  int          `json:"skip"`
	Take  int          `json:"take"`
	Total int          `json:"total"`
	Data  []file.Entry `json:"data"`
}

type FsPathReq struct {
	Path string `json:"path"`
}

type FsPathResp struct {
	Path string `json:"path"`
}

type FsReplaceResp struct {
	Path  string `json:"path"`
	Count int    `json:"count"`
}

type FsWriteReq struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type FsRenameReq struct {
	Path string `json:"path"`
	Name string `json:"name"`
}

type FsMoveReq struct {
	Path   string `json:"path"`
	Target string `json:"target"`
}

type FsChownReq struct {
	Path  string `json:"path"`
	Owner string `json:"owner"`
	Group string `json:"group"`
}

type FsReplaceReq struct {
	Path string `json:"path"`
	Old  string `json:"old"`
	New  string `json:"new"`
}

type FsUploadReq struct {
	Path string                `json:"path"`
	File *multipart.FileHeader `json:"file"`
}

var FsList = typed[FsListReq, FsListResp](func(ctx *gin.Context) {
	var req FsListReq
	if err := ctx.ShouldBindJSON(&req); err != nil || !file.Abs(&req.Path) || req.Skip < 0 || req.Take < 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path must be an absolute path, skip and take must be non-negative"})
		return
	}

	path, total, data, err := file.List(req.Path, req.Skip, req.Take, req.Asc)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, FsListResp{Path: path, Skip: req.Skip, Take: req.Take, Total: total, Data: data})
})

var FsView = typed[FsPathReq, []byte](func(ctx *gin.Context) {
	path := ctx.Query("path")
	if !file.Abs(&path) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path must be an absolute path"})
		return
	}

	if _, err := file.Stat(path); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	file.View(ctx.Writer, ctx.Request, path)
})

var FsUpload = typed[FsUploadReq, FsPathResp](func(ctx *gin.Context) {
	dst := ctx.PostForm("path")
	fileHeader, err := ctx.FormFile("file")
	if err != nil || !file.Abs(&dst) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path must be an absolute path and file is required"})
		return
	}

	name := filepath.Base(fileHeader.Filename)
	src, err := fileHeader.Open()
	if err == nil {
		defer src.Close()
		err = file.Save(dst, name, src)
	}
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, FsPathResp{filepath.Join(dst, name)})
})

var FsDelete = typed[FsPathReq, FsPathResp](func(ctx *gin.Context) {
	var req FsPathReq
	if err := ctx.ShouldBindJSON(&req); err != nil || !file.Abs(&req.Path) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path must be an absolute path"})
		return
	}

	if err := file.Delete(req.Path); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, FsPathResp{req.Path})
})

var FsWrite = typed[FsWriteReq, FsPathResp](func(ctx *gin.Context) {
	var req FsWriteReq
	if err := ctx.ShouldBindJSON(&req); err != nil || !file.Abs(&req.Path) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path must be an absolute path"})
		return
	}

	if err := file.WriteText(req.Path, req.Content); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, FsPathResp{req.Path})
})

var FsRename = typed[FsRenameReq, FsPathResp](func(ctx *gin.Context) {
	var req FsRenameReq
	if err := ctx.ShouldBindJSON(&req); err != nil || !file.Abs(&req.Path) || req.Name == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path must be an absolute path and name is required"})
		return
	}

	newPath, err := file.Rename(req.Path, req.Name)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, FsPathResp{newPath})
})

var FsMkdir = typed[FsPathReq, FsPathResp](func(ctx *gin.Context) {
	var req FsPathReq
	if err := ctx.ShouldBindJSON(&req); err != nil || !file.Abs(&req.Path) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path must be an absolute path"})
		return
	}

	if err := file.Mkdir(req.Path); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, FsPathResp{req.Path})
})

var FsMove = typed[FsMoveReq, FsPathResp](func(ctx *gin.Context) {
	var req FsMoveReq
	if err := ctx.ShouldBindJSON(&req); err != nil || !file.Abs(&req.Path) || !file.Abs(&req.Target) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path and target must be absolute paths"})
		return
	}

	if err := file.Move(req.Path, req.Target); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, FsPathResp{req.Target})
})

var FsCopy = typed[FsMoveReq, FsPathResp](func(ctx *gin.Context) {
	var req FsMoveReq
	if err := ctx.ShouldBindJSON(&req); err != nil || !file.Abs(&req.Path) || !file.Abs(&req.Target) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path and target must be absolute paths"})
		return
	}

	newPath, err := file.Copy(req.Path, req.Target)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, FsPathResp{newPath})
})

var FsChown = typed[FsChownReq, FsPathResp](func(ctx *gin.Context) {
	var req FsChownReq
	if err := ctx.ShouldBindJSON(&req); err != nil || !file.Abs(&req.Path) || req.Owner == "" && req.Group == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path must be an absolute path and owner or group is required"})
		return
	}

	if err := file.Chown(req.Path, req.Owner, req.Group); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, FsPathResp{req.Path})
})

var FsReplace = typed[FsReplaceReq, FsReplaceResp](func(ctx *gin.Context) {
	var req FsReplaceReq
	if err := ctx.ShouldBindJSON(&req); err != nil || !file.Abs(&req.Path) || req.Old == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path must be an absolute path and old is required"})
		return
	}

	count, err := file.ReplaceText(req.Path, req.Old, req.New)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, FsReplaceResp{Path: req.Path, Count: count})
})
