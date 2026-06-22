package repository

import (
	"factory-maintenance-log/internal/model"

	"gorm.io/gorm"
)

type MaintenancePlanRepo struct {
	db *gorm.DB
}

func NewMaintenancePlanRepo(db *gorm.DB) *MaintenancePlanRepo {
	return &MaintenancePlanRepo{db: db}
}

func (r *MaintenancePlanRepo) Create(plan *model.MaintenancePlan) error {
	return r.db.Create(plan).Error
}

func (r *MaintenancePlanRepo) GetByID(id uint64) (*model.MaintenancePlan, error) {
	var plan model.MaintenancePlan
	err := r.db.First(&plan, id).Error
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

func (r *MaintenancePlanRepo) List(equipmentID uint64, status int, page, pageSize int) ([]model.MaintenancePlan, int64, error) {
	var list []model.MaintenancePlan
	var total int64

	query := r.db.Model(&model.MaintenancePlan{})
	if equipmentID > 0 {
		query = query.Where("equipment_id = ?", equipmentID)
	}
	if status > 0 {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	err := query.Preload("Equipment").Order("id DESC").Offset(offset).Limit(pageSize).Find(&list).Error
	return list, total, err
}

func (r *MaintenancePlanRepo) Update(id uint64, updates map[string]interface{}) error {
	return r.db.Model(&model.MaintenancePlan{}).Where("id = ?", id).Updates(updates).Error
}

func (r *MaintenancePlanRepo) Delete(id uint64) error {
	return r.db.Delete(&model.MaintenancePlan{}, id).Error
}

func (r *MaintenancePlanRepo) FindDuePlans() ([]model.MaintenancePlan, error) {
	var plans []model.MaintenancePlan
	err := r.db.Where("status = ? AND auto_generate = ?", model.PlanStatusActive, true).
		Where("next_execution_at IS NOT NULL AND next_execution_at <= NOW()").
		Find(&plans).Error
	return plans, err
}

func (r *MaintenancePlanRepo) FindDueRunningHourPlans() ([]model.MaintenancePlan, error) {
	var plans []model.MaintenancePlan
	err := r.db.Where("status = ? AND auto_generate = ? AND plan_type = ?",
		model.PlanStatusActive, true, model.PlanTypeRunningHours).
		Where("running_hours_trigger IS NOT NULL").
		Find(&plans).Error
	return plans, err
}
