package model

import (
	"time"
)

type EquipmentRuntimeLog struct {
	ID           uint64     `json:"id" gorm:"primaryKey;autoIncrement"`
	EquipmentID  uint64     `json:"equipment_id" gorm:"not null;index"`
	WorkOrderID  *uint64    `json:"work_order_id" gorm:"index"`
	RunningHours float64    `json:"running_hours" gorm:"type:decimal(10,2);not null"`
	DeltaHours   float64    `json:"delta_hours" gorm:"type:decimal(10,2);not null;default:0"`
	RecordedBy   string     `json:"recorded_by" gorm:"size:64"`
	Remark       string     `json:"remark" gorm:"type:text"`
	CreatedAt    time.Time  `json:"created_at" gorm:"autoCreateTime"`

	Equipment Equipment  `json:"equipment,omitempty" gorm:"foreignKey:EquipmentID"`
	WorkOrder WorkOrder  `json:"work_order,omitempty" gorm:"foreignKey:WorkOrderID"`
}

func (EquipmentRuntimeLog) TableName() string {
	return "equipment_runtime_logs"
}

type RuntimeLogCreateRequest struct {
	EquipmentID  uint64  `json:"equipment_id" binding:"required"`
	RunningHours float64 `json:"running_hours" binding:"required"`
	DeltaHours   float64 `json:"delta_hours"`
	RecordedBy   string  `json:"recorded_by"`
	Remark       string  `json:"remark"`
}

type DashboardStats struct {
	TotalEquipment     int                `json:"total_equipment"`
	RunningEquipment   int                `json:"running_equipment"`
	StoppedEquipment   int                `json:"stopped_equipment"`
	RepairingEquipment int                `json:"repairing_equipment"`
	PendingWorkOrders  int64              `json:"pending_work_orders"`
	InProgressOrders   int64              `json:"in_progress_orders"`
	AvgHealthScore     float64            `json:"avg_health_score"`
	HealthDistribution []HealthBucket     `json:"health_distribution"`
	FaultTrend         []FaultTrendItem   `json:"fault_trend"`
	EquipmentHealth    []EquipmentHealth  `json:"equipment_health"`
}

type HealthBucket struct {
	Range string `json:"range"`
	Count int    `json:"count"`
}

type FaultTrendItem struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

type EquipmentHealth struct {
	ID                uint64  `json:"id"`
	Code              string  `json:"code"`
	Name              string  `json:"name"`
	HealthScore       int     `json:"health_score"`
	Status            int     `json:"status"`
	RunningHours      float64 `json:"running_hours"`
	ResponsiblePerson string  `json:"responsible_person"`
}

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type PaginatedResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Total   int64       `json:"total"`
	Page    int         `json:"page"`
	PageSize int        `json:"page_size"`
}

func SuccessResponse(data interface{}) Response {
	return Response{Code: 0, Message: "success", Data: data}
}

func PaginatedSuccessResponse(data interface{}, total int64, page, pageSize int) PaginatedResponse {
	return PaginatedResponse{
		Code:     0,
		Message:  "success",
		Data:     data,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}
}

func ErrorResponse(code int, msg string) Response {
	return Response{Code: code, Message: msg}
}
