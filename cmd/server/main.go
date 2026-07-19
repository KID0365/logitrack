package main

import (
	"log/slog"
	"os"

	"logitrack/config"
	"logitrack/database"
	"logitrack/handler"
	"logitrack/logging"
	"logitrack/model"
	"logitrack/repository"
	"logitrack/router"
	"logitrack/service"
)

func main() {
	logger := logging.New()
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error(
			"load config failed",
			"error", err,
		)
		os.Exit(1)
	}

	db, err := database.ConnectMySQL(cfg)
	if err != nil {
		logger.Error(
			"connect database failed",
			"error", err,
		)
		os.Exit(1)
	}

	if err := db.AutoMigrate(
		&model.Warehouse{},
		&model.Order{},
		&model.TrackingEvent{},
	); err != nil {
		logger.Error(
			"database migration failed",
			"error", err,
		)
		os.Exit(1)
	}

	warehouseRepository :=
		repository.NewWarehouseRepository(db)

	orderRepository :=
		repository.NewOrderRepository(db)

	trackingRepository :=
		repository.NewTrackingRepository(db)

	warehouseService :=
		service.NewWarehouseService(
			warehouseRepository,
		)

	orderService :=
		service.NewOrderService(
			orderRepository,
			warehouseRepository,
			trackingRepository,
		)

	warehouseHandler :=
		handler.NewWarehouseHandler(
			warehouseService,
		)

	orderHandler :=
		handler.NewOrderHandler(
			orderService,
		)

	engine := router.Setup(
		warehouseHandler,
		orderHandler,
		logger,
	)

	logger.Info(
		"server starting",
		"port", cfg.ServerPort,
	)

	if err := engine.Run(
		":" + cfg.ServerPort,
	); err != nil {
		logger.Error(
			"server stopped unexpectedly",
			"error", err,
		)
		os.Exit(1)
	}
}
