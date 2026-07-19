package handler

import (
	"errors"
	"logitrack/dto"
	"logitrack/response"
	"logitrack/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// WarehouseHandler 负责处理仓库相关的 HTTP 请求。
type WarehouseHandler struct {
	warehouseService *service.WarehouseService
}

// NewWarehouseHandler 创建 WarehouseHandler。
func NewWarehouseHandler(
	warehouseService *service.WarehouseService,
) *WarehouseHandler {
	return &WarehouseHandler{
		warehouseService: warehouseService,
	}
}

// CreateWarehouse 处理创建仓库请求。
func (h *WarehouseHandler) CreateWarehouse(c *gin.Context) {
	var req dto.CreateWarehouseRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(
			c,
			http.StatusBadRequest,
			1001,
			"invalid request",
		)
		return
	}

	warehouse, err := h.warehouseService.CreateWarehouse(
		c.Request.Context(),
		req,
	)
	if err != nil {
		if errors.Is(err, service.ErrInvalidWarehouseData) {
			response.Fail(
				c,
				http.StatusBadRequest,
				1001,
				"warehouse fields cannot be blank",
			)
			return
		}

		response.InternalError(c, err)
		return
	}

	response.Success(
		c,
		http.StatusCreated,
		warehouse,
	)
}

// ListWarehouses 处理查询仓库列表请求。
func (h *WarehouseHandler) ListWarehouses(c *gin.Context) {
	warehouses, err := h.warehouseService.ListWarehouses(
		c.Request.Context(),
	)
	if err != nil {
		response.InternalError(c, err)
		return
	}

	response.Success(
		c,
		http.StatusOK,
		warehouses,
	)
}

// GetWarehouse 处理根据 ID 查询仓库请求。
func (h *WarehouseHandler) GetWarehouse(c *gin.Context) {
	idValue := c.Param("id")

	id, err := strconv.ParseUint(idValue, 10, 64)
	if err != nil || id == 0 {
		response.Fail(
			c,
			http.StatusBadRequest,
			1001,
			"invalid warehouse id",
		)
		return
	}

	warehouse, err := h.warehouseService.GetWarehouse(
		c.Request.Context(),
		uint(id),
	)
	if err != nil {
		if errors.Is(err, service.ErrWarehouseNotFound) {
			response.Fail(
				c,
				http.StatusNotFound,
				1005,
				"warehouse not found",
			)
			return
		}

		response.InternalError(c, err)
		return
	}

	response.Success(
		c,
		http.StatusOK,
		warehouse,
	)
}
