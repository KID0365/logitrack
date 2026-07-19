package dto

// ListWarehouseOrdersQuery 表示查询某仓库订单时的查询参数。
type ListWarehouseOrdersQuery struct {
	Page     int    `form:"page" binding:"omitempty,min=1"`
	PageSize int    `form:"page_size" binding:"omitempty,min=1,max=100"`
	Status   string `form:"status" binding:"omitempty,max=32"`
}
