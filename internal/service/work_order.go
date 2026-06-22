package service

import (
	"factory-maintenance-log/internal/model"
	"factory-maintenance-log/internal/repository"
	"fmt"
	"time"
)

type WorkOrderService struct {
	woRepo      *repository.WorkOrderRepo
	equipRepo   *repository.EquipmentRepo
	spareRepo   *repository.SparePartRepo
	runtimeRepo *repository.RuntimeLogRepo
}

func NewWorkOrderService(
	woRepo *repository.WorkOrderRepo,
	equipRepo *repository.EquipmentRepo,
	spareRepo *repository.SparePartRepo,
	runtimeRepo *repository.RuntimeLogRepo,
) *WorkOrderService {
	return &WorkOrderService{
		woRepo:      woRepo,
		equipRepo:   equipRepo,
		spareRepo:   spareRepo,
		runtimeRepo: runtimeRepo,
	}
}

func (s *WorkOrderService) Create(req *model.WorkOrderCreateRequest) (*model.WorkOrder, error) {
	if _, err := s.equipRepo.GetByID(req.EquipmentID); err != nil {
		return nil, fmt.Errorf("关联设备不存在: %w", err)
	}

	wo := &model.WorkOrder{
		OrderNo:          s.woRepo.GenerateOrderNo(),
		EquipmentID:      req.EquipmentID,
		OrderType:        req.OrderType,
		Status:           model.WorkOrderStatusPending,
		FaultDescription: req.FaultDescription,
		ReporterName:     req.ReporterName,
		ReporterContact:  req.ReporterContact,
		Priority:         req.Priority,
	}
	if wo.Priority == 0 {
		wo.Priority = model.PriorityNormal
	}
	if len(req.FaultPhotos) > 0 {
		wo.FaultPhotos = model.JSONStringSlice(req.FaultPhotos)
	}
	if req.MaintenancePlanID > 0 {
		wo.MaintenancePlanID = &req.MaintenancePlanID
	}

	if err := s.woRepo.Create(wo); err != nil {
		return nil, fmt.Errorf("创建工单失败: %w", err)
	}

	if req.OrderType == model.WorkOrderTypeCorrective {
		s.equipRepo.Update(req.EquipmentID, map[string]interface{}{
			"status": model.EquipmentStatusRepairing,
		})
	}

	return wo, nil
}

func (s *WorkOrderService) GetByID(id uint64) (*model.WorkOrder, error) {
	wo, err := s.woRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("工单不存在: %w", err)
	}
	return wo, nil
}

func (s *WorkOrderService) List(req *model.WorkOrderListRequest) ([]model.WorkOrder, int64, error) {
	return s.woRepo.List(req)
}

func (s *WorkOrderService) Assign(id uint64, req *model.WorkOrderAssignRequest) (*model.WorkOrder, error) {
	wo, err := s.woRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("工单不存在: %w", err)
	}
	if wo.Status != model.WorkOrderStatusPending {
		return nil, fmt.Errorf("只有待派单状态的工单才能派单")
	}

	now := time.Now()
	updates := map[string]interface{}{
		"assigned_to": req.AssignedTo,
		"assigned_at": now,
		"status":      model.WorkOrderStatusAssigned,
	}
	if err := s.woRepo.Update(id, updates); err != nil {
		return nil, fmt.Errorf("派单失败: %w", err)
	}
	return s.woRepo.GetByID(id)
}

func (s *WorkOrderService) StartProgress(id uint64) (*model.WorkOrder, error) {
	wo, err := s.woRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("工单不存在: %w", err)
	}
	if wo.Status != model.WorkOrderStatusAssigned {
		return nil, fmt.Errorf("只有已派单状态的工单才能开始处理")
	}

	now := time.Now()
	updates := map[string]interface{}{
		"started_at": now,
		"status":     model.WorkOrderStatusInProgress,
	}
	if err := s.woRepo.Update(id, updates); err != nil {
		return nil, fmt.Errorf("开始处理失败: %w", err)
	}
	return s.woRepo.GetByID(id)
}

func (s *WorkOrderService) Complete(id uint64, req *model.WorkOrderCompleteRequest) (*model.WorkOrder, error) {
	wo, err := s.woRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("工单不存在: %w", err)
	}
	if wo.Status != model.WorkOrderStatusInProgress {
		return nil, fmt.Errorf("只有进行中的工单才能完成")
	}

	now := time.Now()
	updates := map[string]interface{}{
		"resolution":       req.Resolution,
		"actual_duration":  req.ActualDuration,
		"downtime_hours":   req.DowntimeHours,
		"completed_at":     now,
		"status":           model.WorkOrderStatusCompleted,
		"remark":           req.Remark,
	}
	if len(req.ResolutionPhotos) > 0 {
		updates["resolution_photos"] = model.JSONStringSlice(req.ResolutionPhotos)
	}
	if len(req.UsedSpareParts) > 0 {
		updates["used_spare_parts"] = model.UsedSparePartSlice(req.UsedSpareParts)
		for _, used := range req.UsedSpareParts {
			s.spareRepo.DecreaseQuantity(used.PartID, used.Quantity)
		}
	}

	if err := s.woRepo.Update(id, updates); err != nil {
		return nil, fmt.Errorf("完成工单失败: %w", err)
	}

	if wo.OrderType == model.WorkOrderTypeCorrective {
		s.equipRepo.Update(wo.EquipmentID, map[string]interface{}{
			"status": model.EquipmentStatusRunning,
		})
	}

	return s.woRepo.GetByID(id)
}

func (s *WorkOrderService) Close(id uint64) (*model.WorkOrder, error) {
	wo, err := s.woRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("工单不存在: %w", err)
	}
	if wo.Status != model.WorkOrderStatusCompleted {
		return nil, fmt.Errorf("只有已完成的工单才能关闭")
	}

	now := time.Now()
	updates := map[string]interface{}{
		"status":    model.WorkOrderStatusClosed,
		"closed_at": now,
	}
	if err := s.woRepo.Update(id, updates); err != nil {
		return nil, fmt.Errorf("关闭工单失败: %w", err)
	}
	return s.woRepo.GetByID(id)
}
