package router

import (
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/ibisko/huhuvps/internal/file"
)

func FsList(ctx *gin.Context) {
	var req struct {
		Path string `json:"path"`
		Skip int    `json:"skip"`
		Take int    `json:"take"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil || !filepath.IsAbs(req.Path) || req.Skip < 0 || req.Take < 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path must be an absolute path, skip and take must be non-negative"})
		return
	}

	total, data, err := file.List(req.Path, req.Skip, req.Take)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"skip": req.Skip, "take": req.Take, "total": total, "data": data})
}

func FsView(ctx *gin.Context) {
	path := ctx.Query("path")
	if !filepath.IsAbs(path) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path must be an absolute path"})
		return
	}

	if _, err := file.Stat(path); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	file.View(ctx.Writer, ctx.Request, path)
}

func FsUpload(ctx *gin.Context) {
	dst := ctx.PostForm("path")
	fileHeader, err := ctx.FormFile("file")
	if err != nil || !filepath.IsAbs(dst) {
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

	ctx.JSON(http.StatusOK, gin.H{"path": filepath.Join(dst, name)})
}

func FsDelete(ctx *gin.Context) {
	var req struct {
		Path string `json:"path"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil || !filepath.IsAbs(req.Path) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path must be an absolute path"})
		return
	}

	if err := file.Delete(req.Path); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"path": req.Path})
}

func FsWrite(ctx *gin.Context) {
	var req struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil || !filepath.IsAbs(req.Path) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path must be an absolute path"})
		return
	}

	if err := file.WriteText(req.Path, req.Content); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"path": req.Path})
}

func FsRename(ctx *gin.Context) {
	var req struct {
		Path string `json:"path"`
		Name string `json:"name"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil || !filepath.IsAbs(req.Path) || req.Name == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path must be an absolute path and name is required"})
		return
	}

	newPath, err := file.Rename(req.Path, req.Name)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"path": newPath})
}

func FsMkdir(ctx *gin.Context) {
	var req struct {
		Path string `json:"path"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil || !filepath.IsAbs(req.Path) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path must be an absolute path"})
		return
	}

	if err := file.Mkdir(req.Path); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"path": req.Path})
}

func FsMove(ctx *gin.Context) {
	var req struct {
		Path   string `json:"path"`
		Target string `json:"target"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil || !filepath.IsAbs(req.Path) || !filepath.IsAbs(req.Target) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path and target must be absolute paths"})
		return
	}

	if err := file.Move(req.Path, req.Target); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"path": req.Target})
}

func FsCopy(ctx *gin.Context) {
	var req struct {
		Path   string `json:"path"`
		Target string `json:"target"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil || !filepath.IsAbs(req.Path) || !filepath.IsAbs(req.Target) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "path and target must be absolute paths"})
		return
	}

	newPath, err := file.Copy(req.Path, req.Target)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"path": newPath})
}
