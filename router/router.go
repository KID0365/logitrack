package router

import (
	"log/slog"
	"net/http"

	"logitrack/handler"
	"logitrack/middleware"
	"logitrack/response"

	"github.com/gin-gonic/gin"
)

// Setup 创建并配置 Gin 路由。
func Setup(
	warehouseHandler *handler.WarehouseHandler,
	orderHandler *handler.OrderHandler,
	logger *slog.Logger,
) *gin.Engine {
	engine := gin.New()

	engine.Use(
		middleware.RequestID(),
		middleware.RequestLogger(logger),
		middleware.Recovery(logger),
	)

	engine.GET("/health", func(c *gin.Context) {
		response.Success(
			c,
			http.StatusOK,
			gin.H{
				"status": "healthy",
			},
		)
	})

	apiV1 := engine.Group("/api/v1")
	{
		warehouses := apiV1.Group("/warehouses")
		{
			warehouses.POST(
				"",
				warehouseHandler.CreateWarehouse,
			)

			warehouses.GET(
				"",
				warehouseHandler.ListWarehouses,
			)

			warehouses.GET(
				"/:id/orders",
				orderHandler.ListOrdersByWarehouse,
			)

			warehouses.GET(
				"/:id",
				warehouseHandler.GetWarehouse,
			)
		}

		orders := apiV1.Group("/orders")
		{
			orders.POST("", orderHandler.CreateOrder)
			orders.GET("", orderHandler.ListOrders)

			orders.GET(
				"/tracking/:tracking_no",
				orderHandler.GetOrderByTrackingNo,
			)

			orders.GET(
				"/:id/tracking-events",
				orderHandler.ListTrackingEvents,
			)

			orders.PUT(
				"/:id/status",
				orderHandler.UpdateOrderStatus,
			)

			orders.GET(
				"/:id",
				orderHandler.GetOrder,
			)
		}
	}

	return engine
}
