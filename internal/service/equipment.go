package service

import (
	"factory-maintenance-log/internal/model"
	"factory-maintenance-log/internal/repository"
	"fmt"
	"time"
)

type EquipmentService struct {
	repo      *repository.EquipmentRepo
	spareRepo *repository.SparePartRepo
}

func NewEquipmentService(repo *repository.EquipmentRepo, spareRepo *repository.SparePartRepo) *EquipmentService {
	return &EquipmentService{repo: repo, spareRepo: spareRepo}
}

func (s *EquipmentService) Create(req *model.EquipmentCreateRequest) (*model.Equipment, error) {
	existing, _ := s.repo.GetByCode(req.Code)
	if existing != nil {
		return nil, fmt.Errorf("设备编号 %s 已存在", req.Code)
	}

	eq := &model.Equipment{
		Code:              req.Code,
		Name:              req.Name,
		Model:             req.Model,
		Manufacturer:      req.Manufacturer,
		Location:          req.Location,
		ResponsiblePerson: req.ResponsiblePerson,
		Status:            req.Status,
		QRCode:            req.QRCode,
		Remark:            req.Remark,
		RunningHours:      0,
		HealthScore:       100,
	}

	if req.FactoryDate != "" {
		t, err := time.Parse("2006-01-02", req.FactoryDate)
		if err == nil {
			eq.FactoryDate = &t
		}
	}
	if req.InstallDate != "" {
		t, err := time.Parse("2006-01-02", req.InstallDate)
		if err == nil {
			eq.InstallDate = &t
		}
	}
	if eq.Status == 0 {
		eq.Status = model.EquipmentStatusRunning
	}

	if err := s.repo.Create(eq); err != nil {
		return nil, fmt.Errorf("创建设备失败: %w", err)
	}
	return eq, nil
}

func (s *EquipmentService) GetByID(id uint64) (*model.Equipment, error) {
	eq, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("设备不存在: %w", err)
	}
	return eq, nil
}

func (s *EquipmentService) List(req *model.EquipmentListRequest) ([]model.Equipment, int64, error) {
	return s.repo.List(req)
}

func (s *EquipmentService) Update(id uint64, req *model.EquipmentUpdateRequest) (*model.Equipment, error) {
	updates := make(map[string]interface{})

	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Model != "" {
		updates["model"] = req.Model
	}
	if req.Manufacturer != "" {
		updates["manufacturer"] = req.Manufacturer
	}
	if req.FactoryDate != "" {
		t, err := time.Parse("2006-01-02", req.FactoryDate)
		if err == nil {
			updates["factory_date"] = t
		}
	}
	if req.InstallDate != "" {
		t, err := time.Parse("2006-01-02", req.InstallDate)
		if err == nil {
			updates["install_date"] = t
		}
	}
	if req.Location != "" {
		updates["location"] = req.Location
	}
	if req.ResponsiblePerson != "" {
		updates["responsible_person"] = req.ResponsiblePerson
	}
	if req.Status > 0 {
		updates["status"] = req.Status
	}
	if req.RunningHours > 0 {
		updates["running_hours"] = req.RunningHours
	}
	if req.HealthScore > 0 {
		updates["health_score"] = req.HealthScore
	}
	if req.QRCode != "" {
		updates["qrcode"] = req.QRCode
	}
	updates["remark"] = req.Remark

	if err := s.repo.Update(id, updates); err != nil {
		return nil, fmt.Errorf("更新设备失败: %w", err)
	}
	return s.repo.GetByID(id)
}

func (s *EquipmentService) Delete(id uint64) error {
	if _, err := s.repo.GetByID(id); err != nil {
		return fmt.Errorf("设备不存在: %w", err)
	}
	return s.repo.SoftDelete(id)
}

func (s *EquipmentService) UpdateRunningHours(id uint64, hours float64) error {
	return s.repo.UpdateRunningHours(id, hours)
}

func (s *EquipmentService) GetSpareParts(equipmentID uint64) ([]model.SparePart, error) {
	return s.spareRepo.ListByEquipment(equipmentID)
}

func (s *EquipmentService) GetByCode(code string) (*model.Equipment, error) {
	eq, err := s.repo.GetByCode(code)
	if err != nil {
		return nil, fmt.Errorf("设备不存在: %w", err)
	}
	return eq, nil
}
