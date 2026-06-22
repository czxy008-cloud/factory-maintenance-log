package repository

import (
	"factory-maintenance-log/internal/model"

	"gorm.io/gorm"
)

type RuntimeLogRepo struct {
	db *gorm.DB
}

func NewRuntimeLogRepo(db *gorm.DB) *RuntimeLogRepo {
	return &RuntimeLogRepo{db: db}
}

func (r *RuntimeLogRepo) Create(log *model.EquipmentRuntimeLog) error {
	return r.db.Create(log).Error
}

func (r *RuntimeLogRepo) ListByEquipment(equipmentID uint64, limit int) ([]model.EquipmentRuntimeLog, error) {
	var list []model.EquipmentRuntimeLog
	if limit < 1 {
		limit = 50
	}
	err := r.db.Where("equipment_id = ?", equipmentID).
		Order("created_at DESC").
		Limit(limit).
		Find(&list).Error
	return list, err
}

func (r *RuntimeLogRepo) LatestByEquipment(equipmentID uint64) (*model.EquipmentRuntimeLog, error) {
	var log model.EquipmentRuntimeLog
	err := r.db.Where("equipment_id = ?", equipmentID).
		Order("created_at DESC").
		First(&log).Error
	if err != nil {
		return nil, err
	}
	return &log, nil
}
