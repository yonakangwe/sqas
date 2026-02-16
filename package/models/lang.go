package models

type Lang struct {
	Email string `json:"email" form:"email"`
	Lang  string `json:"lang" form:"lang" validate:"required"`
}
