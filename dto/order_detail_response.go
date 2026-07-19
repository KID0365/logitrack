package dto

import "time"

// OrderDetailResponse 表示订单详情接口的响应数据。
type OrderDetailResponse struct {
	ID              uint      `json:"id"`
	TrackingNo      string    `json:"tracking_no"`
	WarehouseID     uint      `json:"warehouse_id"`
	Status          string    `json:"status"`
	SenderName      string    `json:"sender_name"`
	ReceiverName    string    `json:"receiver_name"`
	ReceiverPhone   string    `json:"receiver_phone"`
	ReceiverAddress string    `json:"receiver_address"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
