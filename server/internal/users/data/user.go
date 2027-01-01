package data

type UserEntity struct {
	ID           int64 `gorm:"primaryKey"`
	Email        string
	Username     string
	PasswordHash string
	Role         string
}
