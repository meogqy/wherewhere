package store

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type NotificationStore struct {
	db *gorm.DB
}

func NewNotificationStore(db *gorm.DB) *NotificationStore {
	return &NotificationStore{db: db}
}

func (s *NotificationStore) List(userID uuid.UUID, limit int) ([]AppNotification, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var rows []AppNotification
	err := s.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

func (s *NotificationStore) MarkRead(userID, id uuid.UUID) error {
	now := time.Now()
	res := s.db.Model(&AppNotification{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("read_at", now)
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return res.Error
}

type SOSStore struct {
	db       *gorm.DB
	friends  *FriendStore
	notify   *NotificationStore
	onNotify func(recipientID uuid.UUID, title, body, nType string)
}

func NewSOSStore(db *gorm.DB, friends *FriendStore, notify *NotificationStore) *SOSStore {
	return &SOSStore{db: db, friends: friends, notify: notify}
}

func (s *SOSStore) SetNotifyHook(fn func(recipientID uuid.UUID, title, body, nType string)) {
	s.onNotify = fn
}

func (s *SOSStore) Trigger(userID uuid.UUID, lat, lng float64, message string) (*SOSAlert, error) {
	user, err := s.friends.GetUser(userID)
	if err != nil {
		return nil, err
	}

	alert := &SOSAlert{
		ID:      uuid.New(),
		UserID:  userID,
		Lat:     lat,
		Lng:     lng,
		Message: message,
	}
	if err := s.db.Create(alert).Error; err != nil {
		return nil, err
	}

	friendships, _ := s.friends.ListFriends(userID)
	payload, _ := json.Marshal(map[string]interface{}{
		"sos_id": alert.ID,
		"lat":    lat,
		"lng":    lng,
	})
	title := fmt.Sprintf("%s 正在求助", user.Nickname)
	body := message
	if body == "" {
		body = fmt.Sprintf("%s 发起了 SOS 求助，请尽快查看位置", user.Nickname)
	}

	for _, f := range friendships {
		if f.Status != FriendshipActive && f.Status != FriendshipPaused {
			continue
		}
		recipient := s.friends.FriendUserID(f, userID)
		n := AppNotification{
			ID:      uuid.New(),
			UserID:  recipient,
			ActorID: userID,
			Type:    "sos",
			Title:   title,
			Body:    body,
			Payload: string(payload),
		}
		_ = s.db.Create(&n).Error
		if s.onNotify != nil {
			s.onNotify(recipient, title, body, "sos")
		}
	}
	return alert, nil
}

func (s *SOSStore) Resolve(userID, alertID uuid.UUID) error {
	now := time.Now()
	res := s.db.Model(&SOSAlert{}).
		Where("id = ? AND user_id = ?", alertID, userID).
		Update("resolved_at", now)
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return res.Error
}
