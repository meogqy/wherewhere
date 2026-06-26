package store

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID           uuid.UUID      `gorm:"primaryKey" json:"id"`
	Email        string         `gorm:"uniqueIndex;size:255;not null" json:"email"`
	PasswordHash string         `gorm:"size:255;not null" json:"-"`
	Nickname     string         `gorm:"size:64;not null" json:"nickname"`
	AvatarURL    string         `json:"avatar_url,omitempty"`
	ShareMode    string         `gorm:"size:16;default:balanced" json:"share_mode"`
	CreatedAt    time.Time      `json:"created_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type Device struct {
	ID         uuid.UUID `gorm:"primaryKey" json:"id"`
	UserID     uuid.UUID `gorm:"index;not null" json:"user_id"`
	Platform   string    `gorm:"size:16;not null" json:"platform"`
	PushToken  string    `json:"push_token,omitempty"`
	AppVersion string    `gorm:"size:32" json:"app_version,omitempty"`
	LastSeenAt time.Time `json:"last_seen_at"`
}

type Friendship struct {
	ID          uuid.UUID  `gorm:"primaryKey" json:"id"`
	UserA       uuid.UUID  `gorm:"index;not null" json:"user_a"`
	UserB       uuid.UUID  `gorm:"index;not null" json:"user_b"`
	Status      string     `gorm:"size:16;default:pending" json:"status"`
	PausedBy    *uuid.UUID `json:"paused_by,omitempty"`
	PausedUntil *time.Time `json:"paused_until,omitempty"`
	ConsentAt   *time.Time `json:"consent_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}
