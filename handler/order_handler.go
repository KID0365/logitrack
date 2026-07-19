package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"logitrack/dto"
	"logitrack/response"
	"logitrack/service"

	"github.com/gin-gonic/gin"
)

// OrderHandler 负责处理订单相关 HTTP 请求。
type OrderHandler struct {
	orderService *service.OrderService
}

// NewOrderHandler 创建 OrderHandler。
func NewOrderHandler(
	orderService *service.OrderService,
) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
	}
}

// CreateOrder 处理创建物流订单请求。
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req dto.CreateOrderRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(
			c,
			http.StatusBadRequest,
			1001,
			"invalid request",
		)
		return
	}

	result, err := h.orderService.CreateOrder(
		c.Request.Context(),
		req,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidOrderData):
			response.Fail(
				c,
				http.StatusBadRequest,
				1001,
				"order fields cannot be blank",
			)

		case errors.Is(err, service.ErrWarehouseNotFound):
			response.Fail(
				c,
				http.StatusNotFound,
				1005,
				"warehouse not found",
			)

		default:
			response.InternalError(c, err)
		}

		return
	}

	response.Success(
		c,
		http.StatusCreated,
		result,
	)
}

// GetOrder 处理根据 ID 查询订单的请求。
func (h *OrderHandler) GetOrder(c *gin.Context) {
	idValue := c.Param("id")

	id, err := strconv.ParseUint(idValue, 10, 64)
	if err != nil || id == 0 {
		response.Fail(
			c,
			http.StatusBadRequest,
			1001,
			"invalid order id",
		)
		return
	}

	order, err := h.orderService.GetOrderByID(
		c.Request.Context(),
		uint(id),
	)
	if err != nil {
		if errors.Is(err, service.ErrOrderNotFound) {
			response.Fail(
				c,
				http.StatusNotFound,
				1002,
				"order not found",
			)
			return
		}

		response.InternalError(c, err)
		return
	}

	response.Success(
		c,
		http.StatusOK,
		order,
	)
}

// GetOrderByTrackingNo 处理根据物流单号查询订单的请求。
func (h *OrderHandler) GetOrderByTrackingNo(
	c *gin.Context,
) {
	trackingNo := strings.TrimSpace(
		c.Param("tracking_no"),
	)

	if trackingNo == "" || len(trackingNo) > 32 {
		response.Fail(
			c,
			http.StatusBadRequest,
			1001,
			"invalid tracking number",
		)
		return
	}

	order, err := h.orderService.GetOrderByTrackingNo(
		c.Request.Context(),
		trackingNo,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidOrderData):
			response.Fail(
				c,
				http.StatusBadRequest,
				1001,
				"invalid tracking number",
			)

		case errors.Is(err, service.ErrOrderNotFound):
			response.Fail(
				c,
				http.StatusNotFound,
				1002,
				"order not found",
			)

		default:
			response.InternalError(c, err)
		}

		return
	}

	response.Success(
		c,
		http.StatusOK,
		order,
	)
}

// ListOrders 处理分页查询订单请求。
func (h *OrderHandler) ListOrders(c *gin.Context) {
	var query dto.ListOrdersQuery

	if err := c.ShouldBindQuery(&query); err != nil {
		response.Fail(
			c,
			http.StatusBadRequest,
			1001,
			"invalid query parameters",
		)
		return
	}

	// 显式区分：
	// 1. 没有传 page/page_size，此时由 Service 使用默认值；
	// 2. 显式传入 page=0 或 page_size=0，此时应返回参数错误。
	if err := parsePaginationQuery(
		c,
		&query.Page,
		&query.PageSize,
	); err != nil {
		response.Fail(
			c,
			http.StatusBadRequest,
			1001,
			"invalid pagination parameters",
		)
		return
	}

	// WarehouseID 使用 uint 时，omitempty 无法区分
	// "未提供参数"和"显式传入 warehouse_id=0"，所以单独检查。
	if rawWarehouseID, exists := c.GetQuery(
		"warehouse_id",
	); exists {
		warehouseID, err := strconv.ParseUint(
			rawWarehouseID,
			10,
			64,
		)
		if err != nil || warehouseID == 0 {
			response.Fail(
				c,
				http.StatusBadRequest,
				1001,
				"invalid warehouse id",
			)
			return
		}

		query.WarehouseID = uint(warehouseID)
	}

	result, err := h.orderService.ListOrders(
		c.Request.Context(),
		query,
	)
	if err != nil {
		if errors.Is(
			err,
			service.ErrInvalidOrderFilter,
		) {
			response.Fail(
				c,
				http.StatusBadRequest,
				1001,
				"invalid order filters",
			)
			return
		}

		response.InternalError(c, err)
		return
	}

	response.Success(
		c,
		http.StatusOK,
		result,
	)
}

// UpdateOrderStatus 处理订单状态更新请求。
func (h *OrderHandler) UpdateOrderStatus(
	c *gin.Context,
) {
	idValue := c.Param("id")

	id, err := strconv.ParseUint(idValue, 10, 64)
	if err != nil || id == 0 {
		response.Fail(
			c,
			http.StatusBadRequest,
			1001,
			"invalid order id",
		)
		return
	}

	var req dto.UpdateOrderStatusRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(
			c,
			http.StatusBadRequest,
			1001,
			"invalid request",
		)
		return
	}

	result, err := h.orderService.UpdateOrderStatus(
		c.Request.Context(),
		uint(id),
		req,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrOrderNotFound):
			response.Fail(
				c,
				http.StatusNotFound,
				1002,
				"order not found",
			)

		case errors.Is(err, service.ErrInvalidOrderData),
			errors.Is(err, service.ErrInvalidOrderStatus):
			response.Fail(
				c,
				http.StatusBadRequest,
				1001,
				"invalid order status request",
			)

		case errors.Is(
			err,
			service.ErrInvalidStatusTransition,
		):
			response.Fail(
				c,
				http.StatusConflict,
				1004,
				"invalid order status transition",
			)

		case errors.Is(
			err,
			service.ErrOrderStatusConflict,
		):
			response.Fail(
				c,
				http.StatusConflict,
				1004,
				"order status changed, please retry",
			)

		default:
			response.InternalError(c, err)
		}

		return
	}

	response.Success(
		c,
		http.StatusOK,
		result,
	)
}

// ListTrackingEvents 处理查询订单物流轨迹请求。
func (h *OrderHandler) ListTrackingEvents(
	c *gin.Context,
) {
	idValue := c.Param("id")

	id, err := strconv.ParseUint(idValue, 10, 64)
	if err != nil || id == 0 {
		response.Fail(
			c,
			http.StatusBadRequest,
			1001,
			"invalid order id",
		)
		return
	}

	events, err := h.orderService.ListTrackingEvents(
		c.Request.Context(),
		uint(id),
	)
	if err != nil {
		if errors.Is(err, service.ErrOrderNotFound) {
			response.Fail(
				c,
				http.StatusNotFound,
				1002,
				"order not found",
			)
			return
		}

		response.InternalError(c, err)
		return
	}

	response.Success(
		c,
		http.StatusOK,
		events,
	)
}

// ListOrdersByWarehouse 处理查询指定仓库订单的请求。
func (h *OrderHandler) ListOrdersByWarehouse(
	c *gin.Context,
) {
	idValue := c.Param("id")

	warehouseID, err := strconv.ParseUint(
		idValue,
		10,
		64,
	)
	if err != nil || warehouseID == 0 {
		response.Fail(
			c,
			http.StatusBadRequest,
			1001,
			"invalid warehouse id",
		)
		return
	}

	var query dto.ListWarehouseOrdersQuery

	if err := c.ShouldBindQuery(&query); err != nil {
		response.Fail(
			c,
			http.StatusBadRequest,
			1001,
			"invalid query parameters",
		)
		return
	}

	// 显式检查分页参数，避免 page=0 和 page_size=0
	// 被 omitempty 当成"没有传值"。
	if err := parsePaginationQuery(
		c,
		&query.Page,
		&query.PageSize,
	); err != nil {
		response.Fail(
			c,
			http.StatusBadRequest,
			1001,
			"invalid pagination parameters",
		)
		return
	}

	result, err := h.orderService.ListOrdersByWarehouse(
		c.Request.Context(),
		uint(warehouseID),
		query,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrWarehouseNotFound):
			response.Fail(
				c,
				http.StatusNotFound,
				1005,
				"warehouse not found",
			)

		case errors.Is(
			err,
			service.ErrInvalidOrderFilter,
		):
			response.Fail(
				c,
				http.StatusBadRequest,
				1001,
				"invalid order filters",
			)

		default:
			response.InternalError(c, err)
		}

		return
	}

	response.Success(
		c,
		http.StatusOK,
		result,
	)
}

// parsePaginationQuery 显式解析并校验分页查询参数。
//
// DTO 中的 int 字段配合 omitempty 时，无法区分：
//   - 客户端没有传 page；
//   - 客户端显式传入 page=0。
//
// 因此需要通过 GetQuery 判断参数是否真实存在。
func parsePaginationQuery(
	c *gin.Context,
	page *int,
	pageSize *int,
) error {
	if rawPage, exists := c.GetQuery("page"); exists {
		value, err := strconv.Atoi(rawPage)
		if err != nil || value < 1 {
			return errors.New("invalid page")
		}

		*page = value
	}

	if rawPageSize, exists := c.GetQuery("page_size"); exists {
		value, err := strconv.Atoi(rawPageSize)
		if err != nil || value < 1 || value > 100 {
			return errors.New("invalid page size")
		}

		*pageSize = value
	}

	return nil
}
