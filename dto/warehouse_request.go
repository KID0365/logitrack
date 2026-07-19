package dto

// CreateWarehouseRequest 表示创建仓库接口的请求参数。
type CreateWarehouseRequest struct {
	Name    string `json:"name" binding:"required,max=128"`
	Address string `json:"address" binding:"required,max=255"`
	City    string `json:"city" binding:"required,max=64"`
}
