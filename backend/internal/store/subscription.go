package store

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	PlanMonthly = "monthly"
	PlanYearly  = "yearly"
)

type Subscription struct {
	ID         uuid.UUID `gorm:"primaryKey" json:"id"`
	UserID     uuid.UUID `gorm:"index;not null" json:"user_id"`
	Plan       string    `gorm:"size:32;not null" json:"plan"`
	Store      string    `gorm:"size:32;default:app_store" json:"store"`
	ExternalID string    `gorm:"size:128" json:"external_id,omitempty"`
	ExpiresAt  time.Time `gorm:"index;not null" json:"expires_at"`
	CreatedAt  time.Time `json:"created_at"`
}

type Entitlements struct {
	IsMember     bool `json:"is_member"`
	MaxFriends   int  `json:"max_friends"`
	MaxGeofences int  `json:"max_geofences"`
}

func FreeEntitlements() Entitlements {
	return Entitlements{IsMember: false, MaxFriends: 1, MaxGeofences: 1}
}

func MemberEntitlements() Entitlements {
	return Entitlements{IsMember: true, MaxFriends: 5, MaxGeofences: 999}
}

type SubscriptionStore struct {
	db *gorm.DB
}

func NewSubscriptionStore(db *gorm.DB) *SubscriptionStore {
	return &SubscriptionStore{db: db}
}

func (s *SubscriptionStore) Entitlements(userID uuid.UUID) Entitlements {
	var sub Subscription
	err := s.db.Where("user_id = ? AND expires_at > ?", userID, time.Now()).
		Order("expires_at DESC").
		First(&sub).Error
	if err != nil {
		return FreeEntitlements()
	}
	return MemberEntitlements()
}

func (s *SubscriptionStore) Status(userID uuid.UUID) (*Subscription, Entitlements) {
	ent := s.Entitlements(userID)
	var sub Subscription
	err := s.db.Where("user_id = ? AND expires_at > ?", userID, time.Now()).
		Order("expires_at DESC").
		First(&sub).Error
	if err != nil {
		return nil, ent
	}
	return &sub, ent
}

// GrantDev activates membership in development (sandbox/testing).
func (s *SubscriptionStore) GrantDev(userID uuid.UUID, plan string, days int) (*Subscription, error) {
	if plan == "" {
		plan = PlanYearly
	}
	sub := &Subscription{
		ID:        uuid.New(),
		UserID:    userID,
		Plan:      plan,
		Store:     "dev",
		ExpiresAt: time.Now().AddDate(0, 0, days),
	}
	if err := s.db.Create(sub).Error; err != nil {
		return nil, err
	}
	return sub, nil
}

func (s *SubscriptionStore) UpsertFromStore(userID uuid.UUID, store, plan, externalID string, expiresAt time.Time) (*Subscription, error) {
	var existing Subscription
	err := s.db.Where("user_id = ? AND store = ? AND external_id = ?", userID, store, externalID).First(&existing).Error
	if err == nil {
		existing.Plan = plan
		existing.ExpiresAt = expiresAt
		if err := s.db.Save(&existing).Error; err != nil {
			return nil, err
		}
		return &existing, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	sub := &Subscription{
		ID:         uuid.New(),
		UserID:     userID,
		Plan:       plan,
		Store:      store,
		ExternalID: externalID,
		ExpiresAt:  expiresAt,
	}
	if err := s.db.Create(sub).Error; err != nil {
		return nil, err
	}
	return sub, nil
}

// UpsertAppStore keeps backward compatibility for App Store receipts.
func (s *SubscriptionStore) UpsertAppStore(userID uuid.UUID, plan, externalID string, expiresAt time.Time) (*Subscription, error) {
	return s.UpsertFromStore(userID, "app_store", plan, externalID, expiresAt)
}
