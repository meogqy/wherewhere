package store

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PushTarget struct {
	Platform string
	Token    string
}

type DeviceStore struct {
	db *gorm.DB
}

func NewDeviceStore(db *gorm.DB) *DeviceStore {
	return &DeviceStore{db: db}
}

func (s *DeviceStore) Register(userID uuid.UUID, platform, pushToken, appVersion string) (*Device, error) {
	var device Device
	err := s.db.Where("user_id = ? AND platform = ?", userID, platform).First(&device).Error
	now := time.Now()
	if err == nil {
		device.PushToken = pushToken
		device.AppVersion = appVersion
		device.LastSeenAt = now
		return &device, s.db.Save(&device).Error
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	device = Device{
		ID:         uuid.New(),
		UserID:     userID,
		Platform:   platform,
		PushToken:  pushToken,
		AppVersion: appVersion,
		LastSeenAt: now,
	}
	return &device, s.db.Create(&device).Error
}

func (s *DeviceStore) PushTargets(userID uuid.UUID) []PushTarget {
	var devices []Device
	_ = s.db.Where("user_id = ? AND push_token != ''", userID).Find(&devices).Error
	targets := make([]PushTarget, 0, len(devices))
	seen := map[string]bool{}
	for _, d := range devices {
		key := d.Platform + ":" + d.PushToken
		if d.PushToken != "" && !seen[key] {
			targets = append(targets, PushTarget{Platform: d.Platform, Token: d.PushToken})
			seen[key] = true
		}
	}
	return targets
}
