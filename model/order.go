package model

import "time"

const (
	StatusCreated     = "CREATED"
	StatusPickedUp    = "PICKED_UP"
	StatusInTransit   = "IN_TRANSIT"
	StatusAtStation   = "AT_STATION"
	StatusOutDelivery = "OUT_FOR_DELIVERY"
	StatusDelivered   = "DELIVERED"
	StatusCancelled   = "CANCELLED"
)

// IsValidOrderStatus 判断状态是否是系统支持的订单状态。
func IsValidOrderStatus(status string) bool {
	switch status {
	case StatusCreated,
		StatusPickedUp,
		StatusInTransit,
		StatusAtStation,
		StatusOutDelivery,
		StatusDelivered,
		StatusCancelled:
		return true
	default:
		return false
	}
}

var allowedOrderTransitions = map[string]map[string]struct{}{
	StatusCreated: {
		StatusPickedUp:  {},
		StatusCancelled: {},
	},
	StatusPickedUp: {
		StatusInTransit: {},
		StatusCancelled: {},
	},
	StatusInTransit: {
		StatusAtStation: {},
	},
	StatusAtStation: {
		StatusOutDelivery: {},
	},
	StatusOutDelivery: {
		StatusDelivered: {},
	},
}

// CanTransitionOrderStatus 判断订单能否从当前状态流转到目标状态。
func CanTransitionOrderStatus(
	currentStatus string,
	nextStatus string,
) bool {
	nextStatuses, exists := allowedOrderTransitions[currentStatus]
	if !exists {
		return false
	}

	_, allowed := nextStatuses[nextStatus]
	return allowed
}

// Order 表示一笔物流订单。
type Order struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	TrackingNo      string    `gorm:"size:32;uniqueIndex;not null" json:"tracking_no"`
	WarehouseID     uint      `gorm:"index;not null" json:"warehouse_id"`
	Status          string    `gorm:"size:32;index;not null" json:"status"`
	SenderName      string    `gorm:"size:64;not null" json:"sender_name"`
	ReceiverName    string    `gorm:"size:64;not null" json:"receiver_name"`
	ReceiverPhone   string    `gorm:"size:32;not null" json:"receiver_phone"`
	ReceiverAddress string    `gorm:"size:255;not null" json:"receiver_address"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
