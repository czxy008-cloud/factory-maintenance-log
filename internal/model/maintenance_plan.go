package model

import (
	"time"
)

type MaintenancePlan struct {
	ID                  uint64     `json:"id" gorm:"primaryKey;autoIncrement"`
	EquipmentID         uint64     `json:"equipment_id" gorm:"not null;index"`
	PlanName            string     `json:"plan_name" gorm:"size:128;not null"`
	PlanType            string     `json:"plan_type" gorm:"size:32;not null"`
	CycleInterval       int        `json:"cycle_interval" gorm:"not null;default:1"`
	RunningHoursTrigger *float64   `json:"running_hours_trigger" gorm:"type:decimal(10,2)"`
	LastExecutedAt      *time.Time `json:"last_executed_at"`
	LastRunningHours    *float64   `json:"last_running_hours" gorm:"type:decimal(10,2)"`
	NextExecutionAt     *time.Time `json:"next_execution_at"`
	Description         string     `json:"description" gorm:"type:text"`
	EstimatedDuration   int        `json:"estimated_duration"`
	Status              int        `json:"status" gorm:"not null;default:1;index"`
	AutoGenerate        bool       `json:"auto_generate" gorm:"not null;default:true"`
	CreatedAt           time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt           time.Time  `json:"updated_at" gorm:"autoUpdateTime"`

	Equipment Equipment `json:"equipment,omitempty" gorm:"foreignKey:EquipmentID"`
}

func (MaintenancePlan) TableName() string {
	return "maintenance_plans"
}

const (
	PlanStatusActive   = 1
	PlanStatusInactive = 2
	PlanStatusDone     = 3

	PlanTypeRunningHours = "running_hours"
	PlanTypeDaily        = "daily"
	PlanTypeWeekly       = "weekly"
	PlanTypeMonthly      = "monthly"
	PlanTypeQuarterly    = "quarterly"
	PlanTypeYearly       = "yearly"
)

type MaintenancePlanCreateRequest struct {
	EquipmentID         uint64  `json:"equipment_id" binding:"required"`
	PlanName            string  `json:"plan_name" binding:"required"`
	PlanType            string  `json:"plan_type" binding:"required"`
	CycleInterval       int     `json:"cycle_interval"`
	RunningHoursTrigger float64 `json:"running_hours_trigger"`
	Description         string  `json:"description"`
	EstimatedDuration   int     `json:"estimated_duration"`
	AutoGenerate        bool    `json:"auto_generate"`
}

type MaintenancePlanUpdateRequest struct {
	PlanName            string  `json:"plan_name"`
	PlanType            string  `json:"plan_type"`
	CycleInterval       int     `json:"cycle_interval"`
	RunningHoursTrigger float64 `json:"running_hours_trigger"`
	Description         string  `json:"description"`
	EstimatedDuration   int     `json:"estimated_duration"`
	Status              int     `json:"status"`
	AutoGenerate        bool    `json:"auto_generate"`
}
