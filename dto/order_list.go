package dto

import "time"

// ListOrdersQuery 表示订单列表的查询参数。
type ListOrdersQuery struct {
	Page        int    `form:"page" binding:"omitempty,min=1"`
	PageSize    int    `form:"page_size" binding:"omitempty,min=1,max=100"`
	Status      string `form:"status" binding:"omitempty,max=32"`
	WarehouseID uint   `form:"warehouse_id"`
}

// OrderListItemResponse 表示列表中的一条订单。
type OrderListItemResponse struct {
	ID           uint      `json:"id"`
	TrackingNo   string    `json:"tracking_no"`
	WarehouseID  uint      `json:"warehouse_id"`
	Status       string    `json:"status"`
	ReceiverName string    `json:"receiver_name"`
	CreatedAt    time.Time `json:"created_at"`
}

// OrderListResponse 表示分页订单列表。
type OrderListResponse struct {
	Items    []OrderListItemResponse `json:"items"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"page_size"`
	Total    int64                   `json:"total"`
}
