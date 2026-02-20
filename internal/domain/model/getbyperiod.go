package model

import "time"

type GetByPeriodIn struct {
	UserID      string     `json:"user_id" form:"user_id" example:"a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"`
	ServiceName string     `json:"service_name" form:"service_name" example:"Netflix"`
	StartDate   time.Time  `json:"start_date" form:"start_date" time_format:"2006-01-02T15:04:05Z" example:"2024-01-01T00:00:00Z"`
	EndDate     *time.Time `json:"end_date" form:"end_date" time_format:"2006-01-02T15:04:05Z" example:"2024-12-31T00:00:00Z"`
}
