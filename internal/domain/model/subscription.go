package model

import "time"

type Subscription struct {
	ID          string     `json:"id" swaggerignore:"true"`
	UserID      string     `json:"user_id" example:"a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"`
	ServiceName string     `json:"service_name" example:"Netflix"`
	Price       int        `json:"price" example:"1250"`
	StartDate   time.Time  `json:"start_date" example:"2024-01-01T00:00:00Z"`
	EndDate     *time.Time `json:"end_date" example:"2024-12-31T00:00:00Z"`
}
