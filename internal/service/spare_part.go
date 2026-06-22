package service

import (
	"factory-maintenance-log/internal/model"
	"factory-maintenance-log/internal/repository"
	"fmt"
)

type SparePartService struct {
	repo *repository.SparePartRepo
}

func NewSparePartService(repo *repository.SparePartRepo) *SparePartService {
	return &SparePartService{repo: repo}
}

func (s *SparePartService) Create(req *model.SparePartCreateRequest) (*model.SparePart, error) {
	sp := &model.SparePart{
		EquipmentID:   req.EquipmentID,
		PartCode:      req.PartCode,
		PartName:      req.PartName,
		Specification: req.Specification,
		Quantity:      req.Quantity,
		MinQuantity:   req.MinQuantity,
		UnitPrice:     req.UnitPrice,
		Supplier:      req.Supplier,
		LeadTimeDays:  req.LeadTimeDays,
		Remark:        req.Remark,
	}
	if sp.Quantity < 0 {
		sp.Quantity = 0
	}
	if sp.MinQuantity < 1 {
		sp.MinQuantity = 1
	}
	if err := s.repo.Create(sp); err != nil {
		return nil, fmt.Errorf("创建备件失败: %w", err)
	}
	return sp, nil
}

func (s *SparePartService) GetByID(id uint64) (*model.SparePart, error) {
	sp, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("备件不存在: %w", err)
	}
	return sp, nil
}

func (s *SparePartService) ListByEquipment(equipmentID uint64) ([]model.SparePart, error) {
	return s.repo.ListByEquipment(equipmentID)
}

func (s *SparePartService) Update(id uint64, req *model.SparePartUpdateRequest) (*model.SparePart, error) {
	updates := make(map[string]interface{})
	if req.PartName != "" {
		updates["part_name"] = req.PartName
	}
	if req.Specification != "" {
		updates["specification"] = req.Specification
	}
	if req.Quantity >= 0 {
		updates["quantity"] = req.Quantity
	}
	if req.MinQuantity >= 1 {
		updates["min_quantity"] = req.MinQuantity
	}
	if req.UnitPrice > 0 {
		updates["unit_price"] = req.UnitPrice
	}
	if req.Supplier != "" {
		updates["supplier"] = req.Supplier
	}
	if req.LeadTimeDays > 0 {
		updates["lead_time_days"] = req.LeadTimeDays
	}
	updates["remark"] = req.Remark

	if err := s.repo.Update(id, updates); err != nil {
		return nil, fmt.Errorf("更新备件失败: %w", err)
	}
	return s.repo.GetByID(id)
}

func (s *SparePartService) Delete(id uint64) error {
	if _, err := s.repo.GetByID(id); err != nil {
		return fmt.Errorf("备件不存在: %w", err)
	}
	return s.repo.Delete(id)
}
