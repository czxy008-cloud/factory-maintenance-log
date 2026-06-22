package service

import (
	"factory-maintenance-log/internal/model"
	"factory-maintenance-log/internal/repository"
	"fmt"
	"time"
)

type MaintenancePlanService struct {
	planRepo    *repository.MaintenancePlanRepo
	equipRepo   *repository.EquipmentRepo
	woRepo      *repository.WorkOrderRepo
}

func NewMaintenancePlanService(
	planRepo *repository.MaintenancePlanRepo,
	equipRepo *repository.EquipmentRepo,
	woRepo *repository.WorkOrderRepo,
) *MaintenancePlanService {
	return &MaintenancePlanService{
		planRepo:  planRepo,
		equipRepo: equipRepo,
		woRepo:    woRepo,
	}
}

func (s *MaintenancePlanService) Create(req *model.MaintenancePlanCreateRequest) (*model.MaintenancePlan, error) {
	if _, err := s.equipRepo.GetByID(req.EquipmentID); err != nil {
		return nil, fmt.Errorf("关联设备不存在: %w", err)
	}

	plan := &model.MaintenancePlan{
		EquipmentID:         req.EquipmentID,
		PlanName:            req.PlanName,
		PlanType:            req.PlanType,
		CycleInterval:       req.CycleInterval,
		Description:         req.Description,
		EstimatedDuration:   req.EstimatedDuration,
		Status:              model.PlanStatusActive,
		AutoGenerate:        req.AutoGenerate,
	}

	if req.CycleInterval < 1 {
		plan.CycleInterval = 1
	}

	if req.PlanType == model.PlanTypeRunningHours {
		plan.RunningHoursTrigger = &req.RunningHoursTrigger
		eq, _ := s.equipRepo.GetByID(req.EquipmentID)
		if eq != nil {
			plan.LastRunningHours = &eq.RunningHours
		}
	} else {
		nextExec := s.calculateNextExecution(plan)
		plan.NextExecutionAt = &nextExec
	}

	if err := s.planRepo.Create(plan); err != nil {
		return nil, fmt.Errorf("创建保养计划失败: %w", err)
	}
	return plan, nil
}

func (s *MaintenancePlanService) GetByID(id uint64) (*model.MaintenancePlan, error) {
	plan, err := s.planRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("保养计划不存在: %w", err)
	}
	return plan, nil
}

func (s *MaintenancePlanService) List(equipmentID uint64, status, page, pageSize int) ([]model.MaintenancePlan, int64, error) {
	return s.planRepo.List(equipmentID, status, page, pageSize)
}

func (s *MaintenancePlanService) Update(id uint64, req *model.MaintenancePlanUpdateRequest) (*model.MaintenancePlan, error) {
	updates := make(map[string]interface{})
	if req.PlanName != "" {
		updates["plan_name"] = req.PlanName
	}
	if req.PlanType != "" {
		updates["plan_type"] = req.PlanType
	}
	if req.CycleInterval > 0 {
		updates["cycle_interval"] = req.CycleInterval
	}
	if req.PlanType == model.PlanTypeRunningHours {
		updates["running_hours_trigger"] = req.RunningHoursTrigger
	} else {
		updates["running_hours_trigger"] = nil
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.EstimatedDuration > 0 {
		updates["estimated_duration"] = req.EstimatedDuration
	}
	if req.Status > 0 {
		updates["status"] = req.Status
	}
	updates["auto_generate"] = req.AutoGenerate

	if err := s.planRepo.Update(id, updates); err != nil {
		return nil, fmt.Errorf("更新保养计划失败: %w", err)
	}
	return s.planRepo.GetByID(id)
}

func (s *MaintenancePlanService) Delete(id uint64) error {
	if _, err := s.planRepo.GetByID(id); err != nil {
		return fmt.Errorf("保养计划不存在: %w", err)
	}
	return s.planRepo.Delete(id)
}

func (s *MaintenancePlanService) CheckAndGenerateWorkOrders() ([]model.WorkOrder, error) {
	var generated []model.WorkOrder

	timePlans, err := s.planRepo.FindDuePlans()
	if err != nil {
		return nil, err
	}
	for _, plan := range timePlans {
		wo, err := s.generateWorkOrderForPlan(&plan)
		if err != nil {
			continue
		}
		generated = append(generated, *wo)
	}

	hourPlans, err := s.planRepo.FindDueRunningHourPlans()
	if err != nil {
		return nil, err
	}
	for _, plan := range hourPlans {
		eq, err := s.equipRepo.GetByID(plan.EquipmentID)
		if err != nil {
			continue
		}
		if plan.RunningHoursTrigger == nil || plan.LastRunningHours == nil {
			continue
		}
		elapsed := eq.RunningHours - *plan.LastRunningHours
		if elapsed >= *plan.RunningHoursTrigger {
			wo, err := s.generateWorkOrderForPlan(&plan)
			if err != nil {
				continue
			}
			generated = append(generated, *wo)
		}
	}

	return generated, nil
}

func (s *MaintenancePlanService) generateWorkOrderForPlan(plan *model.MaintenancePlan) (*model.WorkOrder, error) {
	exists, _ := s.woRepo.ExistsByPlanAndStatus(plan.ID, model.WorkOrderStatusPending)
	if exists {
		return nil, fmt.Errorf("该计划已有待处理工单")
	}

	now := time.Now()
	wo := &model.WorkOrder{
		OrderNo:           s.woRepo.GenerateOrderNo(),
		EquipmentID:       plan.EquipmentID,
		MaintenancePlanID: &plan.ID,
		OrderType:         model.WorkOrderTypePreventive,
		Status:            model.WorkOrderStatusPending,
		FaultDescription:  plan.Description,
		Priority:          model.PriorityNormal,
	}

	if err := s.woRepo.Create(wo); err != nil {
		return nil, err
	}

	updates := map[string]interface{}{
		"last_executed_at": now,
	}
	if plan.PlanType == model.PlanTypeRunningHours {
		eq, _ := s.equipRepo.GetByID(plan.EquipmentID)
		if eq != nil {
			updates["last_running_hours"] = eq.RunningHours
		}
	} else {
		nextExec := s.calculateNextExecution(plan)
		updates["next_execution_at"] = nextExec
	}
	s.planRepo.Update(plan.ID, updates)

	return wo, nil
}

func (s *MaintenancePlanService) calculateNextExecution(plan *model.MaintenancePlan) time.Time {
	now := time.Now()
	base := now
	if plan.LastExecutedAt != nil {
		base = *plan.LastExecutedAt
	}

	interval := plan.CycleInterval
	if interval < 1 {
		interval = 1
	}

	switch plan.PlanType {
	case model.PlanTypeDaily:
		return base.AddDate(0, 0, interval)
	case model.PlanTypeWeekly:
		return base.AddDate(0, 0, interval*7)
	case model.PlanTypeMonthly:
		return base.AddDate(0, interval, 0)
	case model.PlanTypeQuarterly:
		return base.AddDate(0, interval*3, 0)
	case model.PlanTypeYearly:
		return base.AddDate(interval, 0, 0)
	default:
		return base.AddDate(0, interval, 0)
	}
}
