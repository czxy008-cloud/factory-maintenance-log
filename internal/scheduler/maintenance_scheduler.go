package scheduler

import (
	"factory-maintenance-log/internal/service"
	"fmt"
	"log"
	"time"
)

type MaintenanceScheduler struct {
	planSvc  *service.MaintenancePlanService
	interval time.Duration
	stopCh   chan struct{}
}

func NewMaintenanceScheduler(planSvc *service.MaintenancePlanService, interval time.Duration) *MaintenanceScheduler {
	if interval <= 0 {
		interval = time.Hour
	}
	return &MaintenanceScheduler{
		planSvc:  planSvc,
		interval: interval,
		stopCh:   make(chan struct{}),
	}
}

func (s *MaintenanceScheduler) Start() {
	log.Printf("[调度器] 保养计划自动生成调度已启动，检查间隔: %v", s.interval)

	ticker := time.NewTicker(s.interval)
	go func() {
		s.runCheck()
		for {
			select {
			case <-ticker.C:
				s.runCheck()
			case <-s.stopCh:
				ticker.Stop()
				log.Println("[调度器] 保养计划调度已停止")
				return
			}
		}
	}()
}

func (s *MaintenanceScheduler) Stop() {
	close(s.stopCh)
}

func (s *MaintenanceScheduler) runCheck() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[调度器] 执行保养计划检查时发生panic: %v", r)
		}
	}()

	generated, err := s.planSvc.CheckAndGenerateWorkOrders()
	if err != nil {
		log.Printf("[调度器] 保养计划检查失败: %v", err)
		return
	}

	if len(generated) > 0 {
		log.Printf("[调度器] 保养计划检查完成，新生成 %d 个待办工单", len(generated))
		for _, wo := range generated {
			log.Printf("  - %s (设备ID: %d, 类型: %s)", wo.OrderNo, wo.EquipmentID, wo.OrderType)
		}
	} else {
		log.Printf("[调度器] 保养计划检查完成，暂无到期计划")
	}
}

func FormatDuration(d time.Duration) string {
	if d >= 24*time.Hour {
		days := int(d / (24 * time.Hour))
		return fmt.Sprintf("%d天", days)
	}
	if d >= time.Hour {
		hours := int(d / time.Hour)
		return fmt.Sprintf("%d小时", hours)
	}
	minutes := int(d / time.Minute)
	return fmt.Sprintf("%d分钟", minutes)
}
