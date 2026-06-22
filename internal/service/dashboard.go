package service

import (
	"factory-maintenance-log/internal/model"
	"factory-maintenance-log/internal/repository"
)

type DashboardService struct {
	equipRepo *repository.EquipmentRepo
	woRepo    *repository.WorkOrderRepo
}

func NewDashboardService(equipRepo *repository.EquipmentRepo, woRepo *repository.WorkOrderRepo) *DashboardService {
	return &DashboardService{equipRepo: equipRepo, woRepo: woRepo}
}

func (s *DashboardService) GetStats() (*model.DashboardStats, error) {
	stats := &model.DashboardStats{}

	statusCount, err := s.equipRepo.CountByStatus()
	if err != nil {
		return nil, err
	}
	stats.TotalEquipment = int(statusCount[model.EquipmentStatusRunning] +
		statusCount[model.EquipmentStatusStopped] +
		statusCount[model.EquipmentStatusRepairing] +
		statusCount[model.EquipmentStatusScrapped])
	stats.RunningEquipment = int(statusCount[model.EquipmentStatusRunning])
	stats.StoppedEquipment = int(statusCount[model.EquipmentStatusStopped])
	stats.RepairingEquipment = int(statusCount[model.EquipmentStatusRepairing])

	woStatusCount, err := s.woRepo.CountByStatus()
	if err != nil {
		return nil, err
	}
	stats.PendingWorkOrders = woStatusCount[model.WorkOrderStatusPending] +
		woStatusCount[model.WorkOrderStatusAssigned]
	stats.InProgressOrders = woStatusCount[model.WorkOrderStatusInProgress]

	avgHealth, err := s.equipRepo.AvgHealthScore()
	if err != nil {
		return nil, err
	}
	stats.AvgHealthScore = avgHealth

	dist, err := s.equipRepo.HealthDistribution()
	if err != nil {
		return nil, err
	}
	stats.HealthDistribution = dist

	trend, err := s.woRepo.FaultTrendByDay(30)
	if err != nil {
		return nil, err
	}
	stats.FaultTrend = trend

	health, err := s.equipRepo.ListHealth()
	if err != nil {
		return nil, err
	}
	stats.EquipmentHealth = health

	return stats, nil
}
