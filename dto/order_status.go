package dto

// UpdateOrderStatusRequest 表示更新订单状态的请求参数。
type UpdateOrderStatusRequest struct {
	Status      string `json:"status" binding:"required,max=32"`
	Location    string `json:"location" binding:"required,max=128"`
	Description string `json:"description" binding:"omitempty,max=255"`
}

// UpdateOrderStatusResponse 表示状态更新成功后的响应。
type UpdateOrderStatusResponse struct {
	ID             uint   `json:"id"`
	TrackingNo     string `json:"tracking_no"`
	PreviousStatus string `json:"previous_status"`
	Status         string `json:"status"`
}
