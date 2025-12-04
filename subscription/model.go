package subscription

import "time"

type Subscription struct {
	ID          string     `json:"id"`
	ServiceName string     `json:"user_id"`
	Price       int        `json:"price"`
	UserID      string     `json:"user_id"`
	StartDate   time.Time  `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
}
