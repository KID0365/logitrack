package dto

// CreateOrderResponse 表示创建订单成功后的响应数据。
type CreateOrderResponse struct {
	ID         uint   `json:"id"`
	TrackingNo string `json:"tracking_no"`
	Status     string `json:"status"`
}
