package model

import "time"

type SparePart struct {
	ID            uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	EquipmentID   uint64    `json:"equipment_id" gorm:"not null;index"`
	PartCode      string    `json:"part_code" gorm:"uniqueIndex;size:64;not null"`
	PartName      string    `json:"part_name" gorm:"size:128;not null"`
	Specification string    `json:"specification" gorm:"size:256"`
	Quantity      int       `json:"quantity" gorm:"not null;default:0"`
	MinQuantity   int       `json:"min_quantity" gorm:"not null;default:1"`
	UnitPrice     float64   `json:"unit_price" gorm:"type:decimal(10,2)"`
	Supplier      string    `json:"supplier" gorm:"size:128"`
	LeadTimeDays  int       `json:"lead_time_days"`
	Remark        string    `json:"remark" gorm:"type:text"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Equipment Equipment `json:"equipment,omitempty" gorm:"foreignKey:EquipmentID"`
}

func (SparePart) TableName() string {
	return "spare_parts"
}

type SparePartCreateRequest struct {
	EquipmentID   uint64  `json:"equipment_id" binding:"required"`
	PartCode      string  `json:"part_code" binding:"required"`
	PartName      string  `json:"part_name" binding:"required"`
	Specification string  `json:"specification"`
	Quantity      int     `json:"quantity"`
	MinQuantity   int     `json:"min_quantity"`
	UnitPrice     float64 `json:"unit_price"`
	Supplier      string  `json:"supplier"`
	LeadTimeDays  int     `json:"lead_time_days"`
	Remark        string  `json:"remark"`
}

type SparePartUpdateRequest struct {
	PartName      string  `json:"part_name"`
	Specification string  `json:"specification"`
	Quantity      int     `json:"quantity"`
	MinQuantity   int     `json:"min_quantity"`
	UnitPrice     float64 `json:"unit_price"`
	Supplier      string  `json:"supplier"`
	LeadTimeDays  int     `json:"lead_time_days"`
	Remark        string  `json:"remark"`
}
