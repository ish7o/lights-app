package switches

import "time"

type Switch struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	IsOn      bool      `json:"is_on"`
	CreatedAt time.Time `json:"created_at"`

	LastOnAt    *time.Time    `json:"last_on_at,omitempty"`
	TotalOnTime time.Duration `json:"total_on_time"`
}
