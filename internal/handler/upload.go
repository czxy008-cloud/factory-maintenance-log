package handler

import (
	"factory-maintenance-log/internal/model"
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

type UploadHandler struct {
	uploadDir string
}

func NewUploadHandler(uploadDir string) *UploadHandler {
	return &UploadHandler{uploadDir: uploadDir}
}

func (h *UploadHandler) UploadPhoto(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "请上传文件: "+err.Error()))
		return
	}

	ext := filepath.Ext(file.Filename)
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" && ext != ".webp" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "仅支持 jpg/jpeg/png/gif/webp 格式的图片"))
		return
	}

	timestamp := time.Now().Format("20060102150405")
	filename := fmt.Sprintf("fault_%s_%d%s", timestamp, time.Now().UnixNano()%1000, ext)
	savePath := filepath.Join(h.uploadDir, filename)

	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "文件保存失败: "+err.Error()))
		return
	}

	url := "/uploads/" + filename
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"filename": filename,
		"url":      url,
		"size":     file.Size,
	}))
}
