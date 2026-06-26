package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/wherewhere/backend/internal/middleware"
	"github.com/wherewhere/backend/internal/store"
)

func (h *Handler) currentUserID(c *gin.Context) (uuid.UUID, error) {
	return uuid.Parse(c.GetString(middleware.ContextUserID))
}

func (h *Handler) CreateInvite(c *gin.Context) {
	userID, err := h.currentUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_USER"})
		return
	}

	var req struct {
		ExpiresInHours int `json:"expires_in_hours"`
	}
	_ = c.ShouldBindJSON(&req)
	ttl := 7 * 24 * time.Hour
	if req.ExpiresInHours > 0 {
		ttl = time.Duration(req.ExpiresInHours) * time.Hour
	}

	invite, err := h.friends.CreateInvite(userID, ttl)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"invite_code": invite.Code,
		"invite_url":  "wherewhere://invite?code=" + invite.Code,
		"expires_at":  invite.ExpiresAt,
	})
}

func (h *Handler) AcceptInvite(c *gin.Context) {
	userID, err := h.currentUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_USER"})
		return
	}

	var req struct {
		InviteCode string `json:"invite_code" binding:"required"`
		Consent    bool   `json:"consent"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || !req.Consent {
		c.JSON(http.StatusBadRequest, gin.H{"error": "CONSENT_REQUIRED"})
		return
	}

	friendship, err := h.friends.AcceptInvite(req.InviteCode, userID)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrInviteInvalid):
			c.JSON(http.StatusBadRequest, gin.H{"error": "INVITE_INVALID"})
		case errors.Is(err, store.ErrInviteSelf):
			c.JSON(http.StatusBadRequest, gin.H{"error": "INVITE_SELF"})
		case errors.Is(err, store.ErrAlreadyFriends):
			c.JSON(http.StatusConflict, gin.H{"error": "ALREADY_FRIENDS"})
		case errors.Is(err, store.ErrFriendLimit):
			c.JSON(http.StatusForbidden, gin.H{"error": "FRIEND_LIMIT"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		}
		return
	}

	friendID := h.friends.FriendUserID(*friendship, userID)
	inviter, _ := h.friends.GetUser(friendID)

	c.JSON(http.StatusOK, gin.H{
		"friendship_id": friendship.ID,
		"friend": gin.H{
			"id":       friendID,
			"nickname": inviter.Nickname,
		},
		"status": friendship.Status,
	})
}

func (h *Handler) ListFriends(c *gin.Context) {
	userID, err := h.currentUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_USER"})
		return
	}

	rows, err := h.friends.ListFriends(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}

	friends := make([]gin.H, 0, len(rows))
	for _, f := range rows {
		friendID := h.friends.FriendUserID(f, userID)
		user, err := h.friends.GetUser(friendID)
		if err != nil {
			continue
		}
		sharing := h.friends.IsSharing(&f, friendID)
		item := gin.H{
			"friendship_id": f.ID,
			"user_id":       friendID,
			"nickname":      user.Nickname,
			"status":        f.Status,
			"is_sharing":    sharing,
		}
		if snap, _ := store.GetSnapshot(c.Request.Context(), h.redis, friendID); snap != nil && sharing {
			item["location"] = gin.H{
				"lat":           snap.Lat,
				"lng":           snap.Lng,
				"battery_pct":   snap.BatteryPct,
				"network_type":  snap.NetworkType,
				"recorded_at":   snap.RecordedAt,
				"staleness_sec": int(time.Since(snap.RecordedAt).Seconds()),
			}
		}
		friends = append(friends, item)
	}

	c.JSON(http.StatusOK, gin.H{"friends": friends})
}

func (h *Handler) PauseSharing(c *gin.Context) {
	userID, err := h.currentUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_USER"})
		return
	}

	var req struct {
		DurationHours *int `json:"duration_hours"`
	}
	_ = c.ShouldBindJSON(&req)

	var duration *time.Duration
	if req.DurationHours != nil {
		d := time.Duration(*req.DurationHours) * time.Hour
		duration = &d
	}

	f, err := h.friends.PauseSharing(userID, duration)
	if err != nil {
		if errors.Is(err, store.ErrFriendshipNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "NOT_FOUND"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":        f.Status,
		"paused_until":  f.PausedUntil,
	})
}

func (h *Handler) ResumeSharing(c *gin.Context) {
	userID, err := h.currentUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_USER"})
		return
	}

	f, err := h.friends.ResumeSharing(userID)
	if err != nil {
		if errors.Is(err, store.ErrFriendshipNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "NOT_FOUND"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": f.Status})
}

func (h *Handler) RemoveFriend(c *gin.Context) {
	userID, err := h.currentUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_USER"})
		return
	}
	friendID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_ID"})
		return
	}

	if err := h.friends.RemoveFriendship(userID, friendID); err != nil {
		if errors.Is(err, store.ErrFriendshipNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "NOT_FOUND"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) PreviewInvite(c *gin.Context) {
	code := c.Param("code")
	var invite store.FriendInvite
	if err := h.db.Where("code = ?", code).First(&invite).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "INVITE_INVALID"})
		return
	}
	if invite.UsedBy != nil || time.Now().After(invite.ExpiresAt) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVITE_INVALID"})
		return
	}
	inviter, err := h.friends.GetUser(invite.InviterID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"invite_code": code,
		"inviter": gin.H{
			"id":       inviter.ID,
			"nickname": inviter.Nickname,
		},
		"expires_at": invite.ExpiresAt,
	})
}
