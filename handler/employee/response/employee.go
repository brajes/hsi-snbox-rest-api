package response

import "time"

type Employee struct {
	ID             int64     `json:"id"`
	FirstName      string    `json:"first_name"`
	JobDescription string    `json:"job_description"`
	SignDate       time.Time `json:"sign_date"`
	UserID         int64     `json:"user_id"`
}
