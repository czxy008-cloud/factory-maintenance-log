package repository

import (
	"factory-maintenance-log/internal/model"

	"gorm.io/gorm"
)

type SparePartRepo struct {
	db *gorm.DB
}

func NewSparePartRepo(db *gorm.DB) *SparePartRepo {
	return &SparePartRepo{db: db}
}

func (r *SparePartRepo) Create(sp *model.SparePart) error {
	return r.db.Create(sp).Error
}

func (r *SparePartRepo) GetByID(id uint64) (*model.SparePart, error) {
	var sp model.SparePart
	err := r.db.First(&sp, id).Error
	if err != nil {
		return nil, err
	}
	return &sp, nil
}

func (r *SparePartRepo) ListByEquipment(equipmentID uint64) ([]model.SparePart, error) {
	var list []model.SparePart
	err := r.db.Where("equipment_id = ?", equipmentID).Find(&list).Error
	return list, err
}

func (r *SparePartRepo) Update(id uint64, updates map[string]interface{}) error {
	return r.db.Model(&model.SparePart{}).Where("id = ?", id).Updates(updates).Error
}

func (r *SparePartRepo) Delete(id uint64) error {
	return r.db.Delete(&model.SparePart{}, id).Error
}

func (r *SparePartRepo) DecreaseQuantity(id uint64, qty int) error {
	return r.db.Model(&model.SparePart{}).
		Where("id = ? AND quantity >= ?", id, qty).
		Update("quantity", gorm.Expr("quantity - ?", qty)).Error
}
