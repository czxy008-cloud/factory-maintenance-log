package handler

import (
	"factory-maintenance-log/internal/model"
	"factory-maintenance-log/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type MaintenancePlanHandler struct {
	svc *service.MaintenancePlanService
}

func NewMaintenancePlanHandler(svc *service.MaintenancePlanService) *MaintenancePlanHandler {
	return &MaintenancePlanHandler{svc: svc}
}

func (h *MaintenancePlanHandler) Create(c *gin.Context) {
	var req model.MaintenancePlanCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "请求参数无效: "+err.Error()))
		return
	}
	plan, err := h.svc.Create(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusCreated, model.SuccessResponse(plan))
}

func (h *MaintenancePlanHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "无效的计划ID"))
		return
	}
	plan, err := h.svc.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(plan))
}

func (h *MaintenancePlanHandler) List(c *gin.Context) {
	var equipmentID uint64
	if eid := c.Query("equipment_id"); eid != "" {
		equipmentID, _ = strconv.ParseUint(eid, 10, 64)
	}
	status, _ := strconv.Atoi(c.Query("status"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	list, total, err := h.svc.List(equipmentID, status, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.PaginatedSuccessResponse(list, total, page, pageSize))
}

func (h *MaintenancePlanHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "无效的计划ID"))
		return
	}
	var req model.MaintenancePlanUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "请求参数无效: "+err.Error()))
		return
	}
	plan, err := h.svc.Update(id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(plan))
}

func (h *MaintenancePlanHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "无效的计划ID"))
		return
	}
	if err := h.svc.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

func (h *MaintenancePlanHandler) TriggerCheck(c *gin.Context) {
	generated, err := h.svc.CheckAndGenerateWorkOrders()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"generated_count": len(generated),
		"work_orders":     generated,
	}))
}
