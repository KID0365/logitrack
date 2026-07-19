package dto

import "time"

// TrackingEventResponse 表示对外返回的一条物流轨迹。
type TrackingEventResponse struct {
	Status      string    `json:"status"`
	Location    string    `json:"location"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}
