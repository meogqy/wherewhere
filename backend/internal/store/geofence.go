package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/wherewhere/backend/pkg/geo"
	"gorm.io/gorm"
)

var ErrGeofenceLimit = errors.New("geofence limit reached")

type GeofenceStore struct {
	db    *gorm.DB
	redis *redis.Client
	subs  *SubscriptionStore
}

func NewGeofenceStore(db *gorm.DB, redis *redis.Client, subs *SubscriptionStore) *GeofenceStore {
	return &GeofenceStore{db: db, redis: redis, subs: subs}
}

func (s *GeofenceStore) List(userID uuid.UUID) ([]Geofence, error) {
	var rows []Geofence
	err := s.db.Where("user_id = ?", userID).Order("created_at ASC").Find(&rows).Error
	return rows, err
}

func (s *GeofenceStore) Create(userID uuid.UUID, g *Geofence) error {
	ent := s.subs.Entitlements(userID)
	var count int64
	if err := s.db.Model(&Geofence{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		return err
	}
	if count >= int64(ent.MaxGeofences) {
		return ErrGeofenceLimit
	}
	g.ID = uuid.New()
	g.UserID = userID
	g.LastState = GeofenceStateUnknown
	if g.RadiusM <= 0 {
		g.RadiusM = 200
	}
	return s.db.Create(g).Error
}

func (s *GeofenceStore) Update(userID uuid.UUID, id uuid.UUID, updates map[string]interface{}) (*Geofence, error) {
	var g Geofence
	if err := s.db.Where("id = ? AND user_id = ?", id, userID).First(&g).Error; err != nil {
		return nil, err
	}
	if err := s.db.Model(&g).Updates(updates).Error; err != nil {
		return nil, err
	}
	if err := s.db.Where("id = ?", id).First(&g).Error; err != nil {
		return nil, err
	}
	return &g, nil
}

func (s *GeofenceStore) Delete(userID, id uuid.UUID) error {
	res := s.db.Where("id = ? AND user_id = ?", id, userID).Delete(&Geofence{})
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return res.Error
}

func geofenceDebounceKey(geofenceID uuid.UUID, direction string) string {
	return fmt.Sprintf("geofence:debounce:%s:%s", geofenceID, direction)
}

// CheckAndNotify evaluates geofences after a location update and notifies friends.
func (s *GeofenceStore) CheckAndNotify(ctx context.Context, userID uuid.UUID, lat, lng float64, friends *FriendStore, onNotify func(recipientID uuid.UUID, title, body, nType string)) error {
	var fences []Geofence
	if err := s.db.Where("user_id = ?", userID).Find(&fences).Error; err != nil {
		return err
	}
	if len(fences) == 0 {
		return nil
	}

	friendships, err := friends.ListFriends(userID)
	if err != nil {
		return err
	}

	user, err := friends.GetUser(userID)
	if err != nil {
		return err
	}

	for i := range fences {
		f := &fences[i]
		inside := geo.Inside(lat, lng, f.Lat, f.Lng, float64(f.RadiusM))
		newState := GeofenceStateOutside
		if inside {
			newState = GeofenceStateInside
		}

		if f.LastState == GeofenceStateUnknown {
			f.LastState = newState
			_ = s.db.Model(f).Update("last_state", newState).Error
			continue
		}
		if f.LastState == newState {
			continue
		}

		direction := "exit"
		notify := f.NotifyExit
		if newState == GeofenceStateInside {
			direction = "enter"
			notify = f.NotifyEnter
		}
		if !notify {
			f.LastState = newState
			_ = s.db.Model(f).Update("last_state", newState).Error
			continue
		}

		if ok, _ := s.redis.SetNX(ctx, geofenceDebounceKey(f.ID, direction), "1", 30*time.Minute).Result(); !ok {
			continue
		}

		now := time.Now()
		f.LastState = newState
		f.LastTriggerAt = &now
		_ = s.db.Model(f).Updates(map[string]interface{}{
			"last_state":      newState,
			"last_trigger_at": now,
		}).Error

		var title, body, nType string
		if direction == "enter" {
			nType = "geofence_enter"
			title = fmt.Sprintf("%s 已到达 %s", user.Nickname, f.Name)
			body = fmt.Sprintf("%s 进入了「%s」", user.Nickname, f.Name)
		} else {
			nType = "geofence_exit"
			title = fmt.Sprintf("%s 已离开 %s", user.Nickname, f.Name)
			body = fmt.Sprintf("%s 离开了「%s」", user.Nickname, f.Name)
		}

		payload, _ := json.Marshal(map[string]interface{}{
			"geofence_id": f.ID,
			"friend_id":   userID,
			"lat":         lat,
			"lng":         lng,
			"name":        f.Name,
		})

		for _, friendship := range friendships {
			if friendship.Status != FriendshipActive && friendship.Status != FriendshipPaused {
				continue
			}
			recipientID := friends.FriendUserID(friendship, userID)
			n := AppNotification{
				ID:      uuid.New(),
				UserID:  recipientID,
				ActorID: userID,
				Type:    nType,
				Title:   title,
				Body:    body,
				Payload: string(payload),
			}
			_ = s.db.Create(&n).Error
			if onNotify != nil {
				onNotify(recipientID, title, body, nType)
			}
		}
	}
	return nil
}
