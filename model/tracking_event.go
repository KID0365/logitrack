package model

import "time"

// TrackingEvent 表示订单的一条物流轨迹。
type TrackingEvent struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	OrderID     uint      `gorm:"index;not null" json:"order_id"`
	Status      string    `gorm:"size:32;not null" json:"status"`
	Location    string    `gorm:"size:128;not null" json:"location"`
	Description string    `gorm:"size:255" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}
