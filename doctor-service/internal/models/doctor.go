package models

type Doctor struct {
	ID             string `json:"doctor_id"`
	FullName       string `json:"full_name"`
	Specialization string `json:"specialization"`
	Email          string `json:"email"`
}
