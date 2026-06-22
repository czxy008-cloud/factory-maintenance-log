package model

import (
	"time"
)

type Equipment struct {
	ID                uint64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Code              string     `json:"code" gorm:"uniqueIndex;size:64;not null"`
	Name              string     `json:"name" gorm:"size:128;not null"`
	Model             string     `json:"model" gorm:"size:128;not null"`
	Manufacturer      string     `json:"manufacturer" gorm:"size:128"`
	FactoryDate       *time.Time `json:"factory_date" gorm:"type:date"`
	InstallDate       *time.Time `json:"install_date" gorm:"type:date"`
	Location          string     `json:"location" gorm:"size:256"`
	ResponsiblePerson string     `json:"responsible_person" gorm:"size:64"`
	Status            int        `json:"status" gorm:"not null;default:1"`
	RunningHours      float64    `json:"running_hours" gorm:"type:decimal(10,2);not null;default:0"`
	HealthScore       int        `json:"health_score" gorm:"not null;default:100"`
	QRCode            string     `json:"qrcode" gorm:"size:256"`
	Remark            string     `json:"remark" gorm:"type:text"`
	CreatedAt         time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt         time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt         *time.Time `json:"deleted_at" gorm:"index"`

	SpareParts        []SparePart       `json:"spare_parts,omitempty" gorm:"foreignKey:EquipmentID"`
	MaintenancePlans  []MaintenancePlan `json:"maintenance_plans,omitempty" gorm:"foreignKey:EquipmentID"`
	WorkOrders        []WorkOrder       `json:"work_orders,omitempty" gorm:"foreignKey:EquipmentID"`
}

func (Equipment) TableName() string {
	return "equipment"
}

const (
	EquipmentStatusRunning   = 1
	EquipmentStatusStopped   = 2
	EquipmentStatusRepairing = 3
	EquipmentStatusScrapped  = 4
)

type EquipmentListRequest struct {
	Page     int    `form:"page" json:"page"`
	PageSize int    `form:"page_size" json:"page_size"`
	Status   int    `form:"status" json:"status"`
	Keyword  string `form:"keyword" json:"keyword"`
}

type EquipmentCreateRequest struct {
	Code              string  `json:"code" binding:"required"`
	Name              string  `json:"name" binding:"required"`
	Model             string  `json:"model" binding:"required"`
	Manufacturer      string  `json:"manufacturer"`
	FactoryDate       string  `json:"factory_date"`
	InstallDate       string  `json:"install_date"`
	Location          string  `json:"location"`
	ResponsiblePerson string  `json:"responsible_person"`
	Status            int     `json:"status"`
	QRCode            string  `json:"qrcode"`
	Remark            string  `json:"remark"`
}

type EquipmentUpdateRequest struct {
	Name              string  `json:"name"`
	Model             string  `json:"model"`
	Manufacturer      string  `json:"manufacturer"`
	FactoryDate       string  `json:"factory_date"`
	InstallDate       string  `json:"install_date"`
	Location          string  `json:"location"`
	ResponsiblePerson string  `json:"responsible_person"`
	Status            int     `json:"status"`
	RunningHours      float64 `json:"running_hours"`
	HealthScore       int     `json:"health_score"`
	QRCode            string  `json:"qrcode"`
	Remark            string  `json:"remark"`
}
