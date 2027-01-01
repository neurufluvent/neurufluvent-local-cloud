package data

type UserEntity struct {
	ID           int64 `gorm:"primaryKey"`
	Email        string `gorm:"uniqueIndex;not null"`
	Username     string
	PasswordHash string `gorm:"not null"`
	Role         string `gorm:"not null"`
}
