package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type JSONStringSlice []string

func (j JSONStringSlice) Value() (driver.Value, error) {
	if j == nil {
		return "[]", nil
	}
	b, err := json.Marshal(j)
	return string(b), err
}

func (j *JSONStringSlice) Scan(value interface{}) error {
	if value == nil {
		*j = JSONStringSlice{}
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case string:
		bytes = []byte(v)
	case []byte:
		bytes = v
	}
	return json.Unmarshal(bytes, j)
}

type UsedSparePart struct {
	PartID   uint64 `json:"part_id"`
	Quantity int    `json:"quantity"`
}

type UsedSparePartSlice []UsedSparePart

func (u UsedSparePartSlice) Value() (driver.Value, error) {
	if u == nil {
		return "[]", nil
	}
	b, err := json.Marshal(u)
	return string(b), err
}

func (u *UsedSparePartSlice) Scan(value interface{}) error {
	if value == nil {
		*u = UsedSparePartSlice{}
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case string:
		bytes = []byte(v)
	case []byte:
		bytes = v
	}
	return json.Unmarshal(bytes, u)
}

type WorkOrder struct {
	ID                uint64           `json:"id" gorm:"primaryKey;autoIncrement"`
	OrderNo           string           `json:"order_no" gorm:"uniqueIndex;size:64;not null"`
	EquipmentID       uint64           `json:"equipment_id" gorm:"not null;index"`
	MaintenancePlanID *uint64          `json:"maintenance_plan_id" gorm:"index"`
	OrderType         string           `json:"order_type" gorm:"size:32;not null"`
	Status            string           `json:"status" gorm:"size:32;not null;default:'pending';index"`
	FaultDescription  string           `json:"fault_description" gorm:"type:text"`
	FaultPhotos       JSONStringSlice  `json:"fault_photos" gorm:"type:json"`
	ReporterName      string           `json:"reporter_name" gorm:"size:64"`
	ReporterContact   string           `json:"reporter_contact" gorm:"size:64"`
	AssignedTo        string           `json:"assigned_to" gorm:"size:64;index"`
	AssignedAt        *time.Time       `json:"assigned_at"`
	StartedAt         *time.Time       `json:"started_at"`
	CompletedAt       *time.Time       `json:"completed_at"`
	ActualDuration    int              `json:"actual_duration"`
	Resolution        string           `json:"resolution" gorm:"type:text"`
	ResolutionPhotos  JSONStringSlice  `json:"resolution_photos" gorm:"type:json"`
	UsedSpareParts    UsedSparePartSlice `json:"used_spare_parts" gorm:"type:json"`
	DowntimeHours     float64          `json:"downtime_hours" gorm:"type:decimal(6,2)"`
	Priority          int              `json:"priority" gorm:"not null;default:2"`
	Remark            string           `json:"remark" gorm:"type:text"`
	CreatedAt         time.Time        `json:"created_at" gorm:"autoCreateTime;index"`
	UpdatedAt         time.Time        `json:"updated_at" gorm:"autoUpdateTime"`
	ClosedAt          *time.Time       `json:"closed_at"`

	Equipment       Equipment       `json:"equipment,omitempty" gorm:"foreignKey:EquipmentID"`
	MaintenancePlan MaintenancePlan `json:"maintenance_plan,omitempty" gorm:"foreignKey:MaintenancePlanID"`
}

func (WorkOrder) TableName() string {
	return "work_orders"
}

const (
	WorkOrderTypePreventive = "preventive"
	WorkOrderTypeCorrective = "corrective"

	WorkOrderStatusPending    = "pending"
	WorkOrderStatusAssigned   = "assigned"
	WorkOrderStatusInProgress = "in_progress"
	WorkOrderStatusCompleted  = "completed"
	WorkOrderStatusClosed     = "closed"

	PriorityUrgent = 1
	PriorityNormal = 2
	PriorityLow    = 3
)

type WorkOrderCreateRequest struct {
	EquipmentID      uint64  `json:"equipment_id" binding:"required"`
	OrderType        string  `json:"order_type" binding:"required"`
	FaultDescription string  `json:"fault_description"`
	FaultPhotos      []string `json:"fault_photos"`
	ReporterName     string  `json:"reporter_name"`
	ReporterContact  string  `json:"reporter_contact"`
	Priority         int     `json:"priority"`
	MaintenancePlanID uint64 `json:"maintenance_plan_id"`
}

type WorkOrderAssignRequest struct {
	AssignedTo string `json:"assigned_to" binding:"required"`
}

type WorkOrderCompleteRequest struct {
	Resolution       string           `json:"resolution" binding:"required"`
	ResolutionPhotos []string         `json:"resolution_photos"`
	UsedSpareParts   []UsedSparePart  `json:"used_spare_parts"`
	ActualDuration   int              `json:"actual_duration"`
	DowntimeHours    float64          `json:"downtime_hours"`
	Remark           string           `json:"remark"`
}

type WorkOrderListRequest struct {
	Page       int    `form:"page" json:"page"`
	PageSize   int    `form:"page_size" json:"page_size"`
	Status     string `form:"status" json:"status"`
	OrderType  string `form:"order_type" json:"order_type"`
	EquipmentID uint64 `form:"equipment_id" json:"equipment_id"`
}
