package handler

import (
	"factory-maintenance-log/internal/model"
	"factory-maintenance-log/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SparePartHandler struct {
	svc *service.SparePartService
}

func NewSparePartHandler(svc *service.SparePartService) *SparePartHandler {
	return &SparePartHandler{svc: svc}
}

func (h *SparePartHandler) Create(c *gin.Context) {
	var req model.SparePartCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "请求参数无效: "+err.Error()))
		return
	}
	sp, err := h.svc.Create(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusCreated, model.SuccessResponse(sp))
}

func (h *SparePartHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "无效的备件ID"))
		return
	}
	sp, err := h.svc.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(sp))
}

func (h *SparePartHandler) ListByEquipment(c *gin.Context) {
	eid, err := strconv.ParseUint(c.Param("equipmentId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "无效的设备ID"))
		return
	}
	list, err := h.svc.ListByEquipment(eid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(list))
}

func (h *SparePartHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "无效的备件ID"))
		return
	}
	var req model.SparePartUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "请求参数无效: "+err.Error()))
		return
	}
	sp, err := h.svc.Update(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(sp))
}

func (h *SparePartHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "无效的备件ID"))
		return
	}
	if err := h.svc.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}
