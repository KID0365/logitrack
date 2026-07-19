package repository

import (
	"context"
	"fmt"

	"logitrack/model"

	"gorm.io/gorm"
)

// TrackingRepository 负责物流轨迹相关的数据库操作。
type TrackingRepository struct {
	db *gorm.DB
}

// NewTrackingRepository 创建 TrackingRepository。
func NewTrackingRepository(
	db *gorm.DB,
) *TrackingRepository {
	return &TrackingRepository{
		db: db,
	}
}

// ListByOrderID 查询某张订单的全部物流轨迹。
func (r *TrackingRepository) ListByOrderID(
	ctx context.Context,
	orderID uint,
) ([]model.TrackingEvent, error) {
	events := make([]model.TrackingEvent, 0)

	if err := r.db.
		WithContext(ctx).
		Where("order_id = ?", orderID).
		Order("created_at ASC, id ASC").
		Find(&events).
		Error; err != nil {
		return nil, fmt.Errorf(
			"list tracking events by order id: %w",
			err,
		)
	}

	return events, nil
}
