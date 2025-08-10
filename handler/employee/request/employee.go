package request

import "time"

type EmployeeInput struct {
	FirstName      string    `json:"first_name"`
	JobDescription string    `json:"job_description" validate:"required"`
	UserID         int64     `json:"user_id" validate:"required"`
	SignDate       time.Time `json:"sign_date"`
}
