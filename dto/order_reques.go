package dto

// CreateOrderRequest 表示创建物流订单的请求参数。
type CreateOrderRequest struct {
	WarehouseID     uint   `json:"warehouse_id" binding:"required"`
	SenderName      string `json:"sender_name" binding:"required,max=64"`
	ReceiverName    string `json:"receiver_name" binding:"required,max=64"`
	ReceiverPhone   string `json:"receiver_phone" binding:"required,max=32"`
	ReceiverAddress string `json:"receiver_address" binding:"required,max=255"`
}
