package model

// LLMConfig is a user-managed model provider configuration.
// Each user can configure multiple models and mark one as active.
type LLMConfig struct {
	ID            string `gorm:"primaryKey"`
	UserID        string `gorm:"index;not null"`
	Name          string `gorm:"not null"`
	BaseURL       string `gorm:"not null"`
	APIKey        string `gorm:"not null"`
	Model         string `gorm:"not null"`
	ContextWindow int    `gorm:"default:128000"`
	IsActive      bool   `gorm:"default:false"`
	CreatedAt     int64
	UpdatedAt     int64
}
