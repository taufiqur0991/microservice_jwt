package models

type User struct {
	ID            uint   `gorm:"primaryKey"`
	Email         string `gorm:"unique"`
	PasswordHash  string
	Username      string
	ActiveTokenID string
}
