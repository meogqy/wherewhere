package store

import (
	"bytes"
	"crypto/rand"
	"errors"
	"math/big"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	FriendshipActive  = "active"
	FriendshipPaused  = "paused"
	FriendshipBlocked = "blocked"

	FreeFriendLimit = 1
)

var (
	ErrFriendLimit      = errors.New("friend limit reached")
	ErrInviteInvalid    = errors.New("invite invalid or expired")
	ErrInviteSelf       = errors.New("cannot accept own invite")
	ErrAlreadyFriends   = errors.New("already friends")
	ErrFriendshipNotFound = errors.New("friendship not found")
	ErrNotFriend        = errors.New("not friends")
)

type FriendInvite struct {
	ID        uuid.UUID  `gorm:"primaryKey" json:"id"`
	InviterID uuid.UUID  `gorm:"index;not null" json:"inviter_id"`
	Code      string     `gorm:"uniqueIndex;size:8;not null" json:"code"`
	ExpiresAt time.Time  `gorm:"not null" json:"expires_at"`
	UsedBy    *uuid.UUID `json:"used_by,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

func OrderUsers(a, b uuid.UUID) (uuid.UUID, uuid.UUID) {
	if bytes.Compare(a[:], b[:]) < 0 {
		return a, b
	}
	return b, a
}

func generateInviteCode() (string, error) {
	const chars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	code := make([]byte, 6)
	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		if err != nil {
			return "", err
		}
		code[i] = chars[n.Int64()]
	}
	return string(code), nil
}

func (s *FriendStore) CreateInvite(inviterID uuid.UUID, ttl time.Duration) (*FriendInvite, error) {
	code, err := generateInviteCode()
	if err != nil {
		return nil, err
	}
	invite := &FriendInvite{
		ID:        uuid.New(),
		InviterID: inviterID,
		Code:      code,
		ExpiresAt: time.Now().Add(ttl),
	}
	if err := s.db.Create(invite).Error; err != nil {
		return nil, err
	}
	return invite, nil
}

func (s *FriendStore) AcceptInvite(code string, accepterID uuid.UUID) (*Friendship, error) {
	var invite FriendInvite
	if err := s.db.Where("code = ?", code).First(&invite).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInviteInvalid
		}
		return nil, err
	}
	if invite.UsedBy != nil || time.Now().After(invite.ExpiresAt) {
		return nil, ErrInviteInvalid
	}
	if invite.InviterID == accepterID {
		return nil, ErrInviteSelf
	}

	var friendship Friendship
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureFriendCapacity(tx, invite.InviterID); err != nil {
			return err
		}
		if err := s.ensureFriendCapacity(tx, accepterID); err != nil {
			return err
		}

		userA, userB := OrderUsers(invite.InviterID, accepterID)
		if err := tx.Where("user_a = ? AND user_b = ?", userA, userB).First(&friendship).Error; err == nil {
			return ErrAlreadyFriends
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		now := time.Now()
		friendship = Friendship{
			ID:        uuid.New(),
			UserA:       userA,
			UserB:       userB,
			Status:      FriendshipActive,
			ConsentAt:   &now,
		}
		if err := tx.Create(&friendship).Error; err != nil {
			return err
		}

		invite.UsedBy = &accepterID
		return tx.Save(&invite).Error
	})
	if err != nil {
		return nil, err
	}
	return &friendship, nil
}

func (s *FriendStore) ensureFriendCapacity(tx *gorm.DB, userID uuid.UUID) error {
	ent := s.subs.Entitlements(userID)
	count, err := s.countActiveFriendships(tx, userID)
	if err != nil {
		return err
	}
	if count >= int64(ent.MaxFriends) {
		return ErrFriendLimit
	}
	return nil
}

func (s *FriendStore) countActiveFriendships(tx *gorm.DB, userID uuid.UUID) (int64, error) {
	var count int64
	err := tx.Model(&Friendship{}).
		Where("(user_a = ? OR user_b = ?) AND status IN ?", userID, userID, []string{FriendshipActive, FriendshipPaused}).
		Count(&count).Error
	return count, err
}

func (s *FriendStore) ListFriends(userID uuid.UUID) ([]Friendship, error) {
	var rows []Friendship
	err := s.db.Where("(user_a = ? OR user_b = ?) AND status IN ?", userID, userID, []string{FriendshipActive, FriendshipPaused}).
		Order("created_at DESC").
		Find(&rows).Error
	return rows, err
}

func (s *FriendStore) GetFriendship(userID, friendID uuid.UUID) (*Friendship, error) {
	userA, userB := OrderUsers(userID, friendID)
	var f Friendship
	err := s.db.Where("user_a = ? AND user_b = ? AND status IN ?", userA, userB, []string{FriendshipActive, FriendshipPaused}).
		First(&f).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFriend
	}
	return &f, err
}

func (s *FriendStore) FriendUserID(f Friendship, self uuid.UUID) uuid.UUID {
	if f.UserA == self {
		return f.UserB
	}
	return f.UserA
}

func (s *FriendStore) IsSharing(f *Friendship, subject uuid.UUID) bool {
	if f.Status != FriendshipActive && f.Status != FriendshipPaused {
		return false
	}
	if f.PausedBy == nil {
		return true
	}
	if *f.PausedBy != subject {
		return true
	}
	if f.PausedUntil != nil && time.Now().After(*f.PausedUntil) {
		return true
	}
	return false
}

func (s *FriendStore) PauseSharing(userID uuid.UUID, duration *time.Duration) (*Friendship, error) {
	// Pause applies to all active friendships where user is participant
	// For MVP with 1 friend, pause the single friendship
	friends, err := s.ListFriends(userID)
	if err != nil {
		return nil, err
	}
	if len(friends) == 0 {
		return nil, ErrFriendshipNotFound
	}

	var target *Friendship
	for i := range friends {
		if friends[i].Status == FriendshipActive || friends[i].Status == FriendshipPaused {
			target = &friends[i]
			break
		}
	}
	if target == nil {
		return nil, ErrFriendshipNotFound
	}

	now := time.Now()
	target.PausedBy = &userID
	target.Status = FriendshipPaused
	if duration != nil {
		until := now.Add(*duration)
		target.PausedUntil = &until
	} else {
		target.PausedUntil = nil
	}
	if err := s.db.Save(target).Error; err != nil {
		return nil, err
	}
	return target, nil
}

func (s *FriendStore) ResumeSharing(userID uuid.UUID) (*Friendship, error) {
	friends, err := s.ListFriends(userID)
	if err != nil {
		return nil, err
	}
	for i := range friends {
		f := &friends[i]
		if f.PausedBy != nil && *f.PausedBy == userID {
			f.PausedBy = nil
			f.PausedUntil = nil
			f.Status = FriendshipActive
			if err := s.db.Save(f).Error; err != nil {
				return nil, err
			}
			return f, nil
		}
	}
	return nil, ErrFriendshipNotFound
}

func (s *FriendStore) RemoveFriendship(userID, friendID uuid.UUID) error {
	userA, userB := OrderUsers(userID, friendID)
	res := s.db.Where("user_a = ? AND user_b = ?", userA, userB).Delete(&Friendship{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrFriendshipNotFound
	}
	return nil
}

type FriendStore struct {
	db   *gorm.DB
	subs *SubscriptionStore
}

func NewFriendStore(db *gorm.DB, subs *SubscriptionStore) *FriendStore {
	return &FriendStore{db: db, subs: subs}
}

func (s *FriendStore) GetUser(id uuid.UUID) (*User, error) {
	var u User
	if err := s.db.First(&u, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}
