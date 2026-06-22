package handler

import (
	"factory-maintenance-log/internal/model"
	"factory-maintenance-log/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type EquipmentHandler struct {
	svc *service.EquipmentService
}

func NewEquipmentHandler(svc *service.EquipmentService) *EquipmentHandler {
	return &EquipmentHandler{svc: svc}
}

func (h *EquipmentHandler) Create(c *gin.Context) {
	var req model.EquipmentCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "请求参数无效: "+err.Error()))
		return
	}
	eq, err := h.svc.Create(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusCreated, model.SuccessResponse(eq))
}

func (h *EquipmentHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "无效的设备ID"))
		return
	}
	eq, err := h.svc.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(eq))
}

func (h *EquipmentHandler) List(c *gin.Context) {
	var req model.EquipmentListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "查询参数无效"))
		return
	}
	list, total, err := h.svc.List(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.PaginatedSuccessResponse(list, total, req.Page, req.PageSize))
}

func (h *EquipmentHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "无效的设备ID"))
		return
	}
	var req model.EquipmentUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "请求参数无效: "+err.Error()))
		return
	}
	eq, err := h.svc.Update(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(eq))
}

func (h *EquipmentHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "无效的设备ID"))
		return
	}
	if err := h.svc.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

func (h *EquipmentHandler) GetSpareParts(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "无效的设备ID"))
		return
	}
	list, err := h.svc.GetSpareParts(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(list))
}

func (h *EquipmentHandler) GetByCode(c *gin.Context) {
	code := c.Param("code")
	eq, err := h.svc.GetByCode(code)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "设备不存在"))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(eq))
}

func (h *EquipmentHandler) QRCodeRedirect(c *gin.Context) {
	code := c.Param("code")
	eq, err := h.svc.GetByCode(code)
	if err != nil {
		c.String(http.StatusNotFound, "设备不存在: "+code)
		return
	}
	c.HTML(http.StatusOK, "qrcode.html", gin.H{
		"equipment": eq,
	})
}
