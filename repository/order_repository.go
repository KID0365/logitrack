package repository

import (
	"context"
	"errors"
	"fmt"

	"logitrack/model"

	"gorm.io/gorm"
)

// ErrOrderNotFound 表示数据库中没有找到对应订单。
var ErrOrderNotFound = errors.New("order not found")

// ErrOrderStatusChanged 表示订单当前状态已经发生变化。
var ErrOrderStatusChanged = errors.New("order status changed")

// OrderListFilter 表示数据库层的订单筛选条件。
type OrderListFilter struct {
	Status      string
	WarehouseID uint
	Offset      int
	Limit       int
}

// OrderRepository 负责订单及相关数据的数据库操作。
type OrderRepository struct {
	db *gorm.DB
}

// NewOrderRepository 创建 OrderRepository。
func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

// CreateWithInitialEvent 在同一个事务中创建订单和首条物流轨迹。
func (r *OrderRepository) CreateWithInitialEvent(
	ctx context.Context,
	order *model.Order,
	event *model.TrackingEvent,
) error {
	err := r.db.
		WithContext(ctx).
		Transaction(func(tx *gorm.DB) error {
			if err := tx.Create(order).Error; err != nil {
				return fmt.Errorf("create order: %w", err)
			}

			// 订单插入后，GORM 会把数据库生成的主键写回 order.ID。
			event.OrderID = order.ID

			if err := tx.Create(event).Error; err != nil {
				return fmt.Errorf("create initial tracking event: %w", err)
			}

			return nil
		})

	if err != nil {
		return fmt.Errorf("create order transaction: %w", err)
	}

	return nil
}

// GetByID 根据主键查询订单。
func (r *OrderRepository) GetByID(
	ctx context.Context,
	id uint,
) (*model.Order, error) {
	var order model.Order

	err := r.db.
		WithContext(ctx).
		First(&order, id).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrOrderNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get order by id: %w", err)
	}

	return &order, nil
}

// GetByTrackingNo 根据物流单号查询订单。
func (r *OrderRepository) GetByTrackingNo(
	ctx context.Context,
	trackingNo string,
) (*model.Order, error) {
	var order model.Order

	err := r.db.
		WithContext(ctx).
		Where("tracking_no = ?", trackingNo).
		First(&order).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrOrderNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get order by tracking number: %w", err)
	}

	return &order, nil
}

// List 分页查询订单，并返回符合条件的总数。
func (r *OrderRepository) List(
	ctx context.Context,
	filter OrderListFilter,
) ([]model.Order, int64, error) {
	query := r.db.
		WithContext(ctx).
		Model(&model.Order{})

	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	if filter.WarehouseID != 0 {
		query = query.Where(
			"warehouse_id = ?",
			filter.WarehouseID,
		)
	}

	var total int64

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf(
			"count orders: %w",
			err,
		)
	}

	orders := make([]model.Order, 0)

	if err := query.
		Order("created_at DESC, id DESC").
		Offset(filter.Offset).
		Limit(filter.Limit).
		Find(&orders).
		Error; err != nil {
		return nil, 0, fmt.Errorf(
			"list orders: %w",
			err,
		)
	}

	return orders, total, nil
}

// UpdateStatusWithEvent 在同一事务中更新订单状态并写入物流轨迹。
func (r *OrderRepository) UpdateStatusWithEvent(
	ctx context.Context,
	orderID uint,
	currentStatus string,
	nextStatus string,
	event *model.TrackingEvent,
) error {
	err := r.db.
		WithContext(ctx).
		Transaction(func(tx *gorm.DB) error {
			result := tx.
				Model(&model.Order{}).
				Where(
					"id = ? AND status = ?",
					orderID,
					currentStatus,
				).
				Update("status", nextStatus)

			if result.Error != nil {
				return fmt.Errorf(
					"update order status: %w",
					result.Error,
				)
			}

			if result.RowsAffected == 0 {
				return ErrOrderStatusChanged
			}

			event.OrderID = orderID

			if err := tx.Create(event).Error; err != nil {
				return fmt.Errorf(
					"create tracking event: %w",
					err,
				)
			}

			return nil
		})

	if err != nil {
		return fmt.Errorf(
			"update order status transaction: %w",
			err,
		)
	}

	return nil
}
