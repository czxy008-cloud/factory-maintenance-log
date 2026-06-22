package repository

import (
	"factory-maintenance-log/internal/model"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type WorkOrderRepo struct {
	db *gorm.DB
}

func NewWorkOrderRepo(db *gorm.DB) *WorkOrderRepo {
	return &WorkOrderRepo{db: db}
}

func (r *WorkOrderRepo) Create(wo *model.WorkOrder) error {
	return r.db.Create(wo).Error
}

func (r *WorkOrderRepo) GetByID(id uint64) (*model.WorkOrder, error) {
	var wo model.WorkOrder
	err := r.db.Preload("Equipment").Preload("MaintenancePlan").First(&wo, id).Error
	if err != nil {
		return nil, err
	}
	return &wo, nil
}

func (r *WorkOrderRepo) GetByOrderNo(orderNo string) (*model.WorkOrder, error) {
	var wo model.WorkOrder
	err := r.db.Where("order_no = ?", orderNo).First(&wo).Error
	if err != nil {
		return nil, err
	}
	return &wo, nil
}

func (r *WorkOrderRepo) List(req *model.WorkOrderListRequest) ([]model.WorkOrder, int64, error) {
	var list []model.WorkOrder
	var total int64

	query := r.db.Model(&model.WorkOrder{})
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}
	if req.OrderType != "" {
		query = query.Where("order_type = ?", req.OrderType)
	}
	if req.EquipmentID > 0 {
		query = query.Where("equipment_id = ?", req.EquipmentID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	err := query.Preload("Equipment").
		Order("id DESC").
		Offset(offset).Limit(pageSize).
		Find(&list).Error
	return list, total, err
}

func (r *WorkOrderRepo) Update(id uint64, updates map[string]interface{}) error {
	return r.db.Model(&model.WorkOrder{}).Where("id = ?", id).Updates(updates).Error
}

func (r *WorkOrderRepo) CountByStatus() (map[string]int64, error) {
	type statusCount struct {
		Status string `json:"status"`
		Count  int64  `json:"count"`
	}
	var results []statusCount
	err := r.db.Model(&model.WorkOrder{}).
		Select("status, COUNT(*) as count").
		Group("status").
		Find(&results).Error
	if err != nil {
		return nil, err
	}
	m := make(map[string]int64)
	for _, r := range results {
		m[r.Status] = r.Count
	}
	return m, nil
}

func (r *WorkOrderRepo) FaultTrendByDay(days int) ([]model.FaultTrendItem, error) {
	var items []model.FaultTrendItem
	startDate := time.Now().AddDate(0, 0, -days).Format("2006-01-02")
	err := r.db.Model(&model.WorkOrder{}).
		Select("DATE(created_at) as date, COUNT(*) as count").
		Where("order_type = ? AND created_at >= ?", model.WorkOrderTypeCorrective, startDate).
		Group("DATE(created_at)").
		Order("date ASC").
		Find(&items).Error
	return items, err
}

func (r *WorkOrderRepo) ExistsByPlanAndStatus(planID uint64, status string) (bool, error) {
	var count int64
	err := r.db.Model(&model.WorkOrder{}).
		Where("maintenance_plan_id = ? AND status IN ?", planID, []string{model.WorkOrderStatusPending, model.WorkOrderStatusAssigned, model.WorkOrderStatusInProgress}).
		Count(&count).Error
	return count > 0, err
}

func (r *WorkOrderRepo) GenerateOrderNo() string {
	now := time.Now()
	prefix := fmt.Sprintf("WO-%s", now.Format("20060102"))
	var count int64
	r.db.Model(&model.WorkOrder{}).
		Where("order_no LIKE ?", prefix+"%").
		Count(&count)
	return fmt.Sprintf("%s-%03d", prefix, count+1)
}
