package store

import (
	"time"

	"github.com/google/uuid"
)

const (
	FreeGeofenceLimit    = 1
	GeofenceStateInside  = "inside"
	GeofenceStateOutside = "outside"
	GeofenceStateUnknown = "unknown"
)

type Geofence struct {
	ID            uuid.UUID  `gorm:"primaryKey" json:"id"`
	UserID        uuid.UUID  `gorm:"index;not null" json:"user_id"`
	Name          string     `gorm:"size:64;not null" json:"name"`
	Lat           float64    `gorm:"not null" json:"lat"`
	Lng           float64    `gorm:"not null" json:"lng"`
	RadiusM       int        `gorm:"not null;default:200" json:"radius_m"`
	NotifyEnter   bool       `gorm:"default:true" json:"notify_enter"`
	NotifyExit    bool       `gorm:"default:true" json:"notify_exit"`
	LastState     string     `gorm:"size:16;default:unknown" json:"last_state"`
	LastTriggerAt *time.Time `json:"last_trigger_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

type AppNotification struct {
	ID        uuid.UUID  `gorm:"primaryKey" json:"id"`
	UserID    uuid.UUID  `gorm:"index;not null" json:"user_id"`
	ActorID   uuid.UUID  `gorm:"index" json:"actor_id"`
	Type      string     `gorm:"size:32;not null" json:"type"`
	Title     string     `gorm:"size:128;not null" json:"title"`
	Body      string     `gorm:"size:512" json:"body"`
	Payload   string     `gorm:"type:text" json:"payload,omitempty"`
	ReadAt    *time.Time `json:"read_at,omitempty"`
	CreatedAt time.Time  `gorm:"index" json:"created_at"`
}

type SOSAlert struct {
	ID        uuid.UUID  `gorm:"primaryKey" json:"id"`
	UserID    uuid.UUID  `gorm:"index;not null" json:"user_id"`
	Lat       float64    `gorm:"not null" json:"lat"`
	Lng       float64    `gorm:"not null" json:"lng"`
	Message   string     `gorm:"size:256" json:"message,omitempty"`
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}
