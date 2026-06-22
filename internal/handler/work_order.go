package handler

import (
	"factory-maintenance-log/internal/model"
	"factory-maintenance-log/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type WorkOrderHandler struct {
	svc *service.WorkOrderService
}

func NewWorkOrderHandler(svc *service.WorkOrderService) *WorkOrderHandler {
	return &WorkOrderHandler{svc: svc}
}

func (h *WorkOrderHandler) Create(c *gin.Context) {
	var req model.WorkOrderCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "请求参数无效: "+err.Error()))
		return
	}
	wo, err := h.svc.Create(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusCreated, model.SuccessResponse(wo))
}

func (h *WorkOrderHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "无效的工单ID"))
		return
	}
	wo, err := h.svc.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(wo))
}

func (h *WorkOrderHandler) List(c *gin.Context) {
	var req model.WorkOrderListRequest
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

func (h *WorkOrderHandler) Assign(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "无效的工单ID"))
		return
	}
	var req model.WorkOrderAssignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "请求参数无效: "+err.Error()))
		return
	}
	wo, err := h.svc.Assign(id, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(wo))
}

func (h *WorkOrderHandler) StartProgress(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "无效的工单ID"))
		return
	}
	wo, err := h.svc.StartProgress(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(wo))
}

func (h *WorkOrderHandler) Complete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "无效的工单ID"))
		return
	}
	var req model.WorkOrderCompleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "请求参数无效: "+err.Error()))
		return
	}
	wo, err := h.svc.Complete(id, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(wo))
}

func (h *WorkOrderHandler) Close(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "无效的工单ID"))
		return
	}
	wo, err := h.svc.Close(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(wo))
}
