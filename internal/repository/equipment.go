package repository

import (
	"factory-maintenance-log/internal/model"

	"gorm.io/gorm"
)

type EquipmentRepo struct {
	db *gorm.DB
}

func NewEquipmentRepo(db *gorm.DB) *EquipmentRepo {
	return &EquipmentRepo{db: db}
}

func (r *EquipmentRepo) Create(eq *model.Equipment) error {
	return r.db.Create(eq).Error
}

func (r *EquipmentRepo) GetByID(id uint64) (*model.Equipment, error) {
	var eq model.Equipment
	err := r.db.Where("id = ? AND deleted_at IS NULL", id).First(&eq).Error
	if err != nil {
		return nil, err
	}
	return &eq, nil
}

func (r *EquipmentRepo) GetByCode(code string) (*model.Equipment, error) {
	var eq model.Equipment
	err := r.db.Where("code = ? AND deleted_at IS NULL", code).First(&eq).Error
	if err != nil {
		return nil, err
	}
	return &eq, nil
}

func (r *EquipmentRepo) List(req *model.EquipmentListRequest) ([]model.Equipment, int64, error) {
	var list []model.Equipment
	var total int64

	query := r.db.Model(&model.Equipment{}).Where("deleted_at IS NULL")

	if req.Status > 0 {
		query = query.Where("status = ?", req.Status)
	}
	if req.Keyword != "" {
		kw := "%" + req.Keyword + "%"
		query = query.Where("name LIKE ? OR code LIKE ? OR model LIKE ?", kw, kw, kw)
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

	err := query.Order("id DESC").Offset(offset).Limit(pageSize).Find(&list).Error
	return list, total, err
}

func (r *EquipmentRepo) Update(id uint64, updates map[string]interface{}) error {
	return r.db.Model(&model.Equipment{}).Where("id = ? AND deleted_at IS NULL", id).Updates(updates).Error
}

func (r *EquipmentRepo) SoftDelete(id uint64) error {
	return r.db.Model(&model.Equipment{}).Where("id = ?", id).Update("deleted_at", gorm.Expr("NOW()")).Error
}

func (r *EquipmentRepo) UpdateRunningHours(id uint64, hours float64) error {
	return r.db.Model(&model.Equipment{}).Where("id = ?", id).Update("running_hours", hours).Error
}

func (r *EquipmentRepo) CountByStatus() (map[int]int64, error) {
	type statusCount struct {
		Status int   `json:"status"`
		Count  int64 `json:"count"`
	}
	var results []statusCount
	err := r.db.Model(&model.Equipment{}).
		Select("status, COUNT(*) as count").
		Where("deleted_at IS NULL").
		Group("status").
		Find(&results).Error
	if err != nil {
		return nil, err
	}
	m := make(map[int]int64)
	for _, r := range results {
		m[r.Status] = r.Count
	}
	return m, nil
}

func (r *EquipmentRepo) AvgHealthScore() (float64, error) {
	var avg float64
	err := r.db.Model(&model.Equipment{}).
		Where("deleted_at IS NULL").
		Select("AVG(health_score)").
		Scan(&avg).Error
	return avg, err
}

func (r *EquipmentRepo) HealthDistribution() ([]model.HealthBucket, error) {
	type raw struct {
		Bucket string `json:"bucket"`
		Count  int    `json:"count"`
	}
	var results []raw
	err := r.db.Model(&model.Equipment{}).
		Select(`CASE
			WHEN health_score >= 90 THEN '90-100'
			WHEN health_score >= 70 THEN '70-89'
			WHEN health_score >= 50 THEN '50-69'
			ELSE '0-49'
		END AS bucket, COUNT(*) as count`).
		Where("deleted_at IS NULL").
		Group("bucket").
		Find(&results).Error
	if err != nil {
		return nil, err
	}
	var buckets []model.HealthBucket
	for _, r := range results {
		buckets = append(buckets, model.HealthBucket{Range: r.Bucket, Count: r.Count})
	}
	return buckets, nil
}

func (r *EquipmentRepo) ListHealth() ([]model.EquipmentHealth, error) {
	var list []model.EquipmentHealth
	err := r.db.Model(&model.Equipment{}).
		Select("id, code, name, health_score, status, running_hours, responsible_person").
		Where("deleted_at IS NULL").
		Order("health_score ASC").
		Find(&list).Error
	return list, err
}

func (r *EquipmentRepo) Total() (int64, error) {
	var count int64
	err := r.db.Model(&model.Equipment{}).Where("deleted_at IS NULL").Count(&count).Error
	return count, err
}
