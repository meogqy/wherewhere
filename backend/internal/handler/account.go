package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wherewhere/backend/internal/store"
	"gorm.io/gorm"
)

func (h *Handler) DeleteAccount(c *gin.Context) {
	userID, err := h.currentUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_USER"})
		return
	}

	var req struct {
		Confirm bool `json:"confirm"`
	}
	_ = c.ShouldBindJSON(&req)
	if !req.Confirm {
		c.JSON(http.StatusBadRequest, gin.H{"error": "CONFIRM_REQUIRED"})
		return
	}

	err = h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_a = ? OR user_b = ?", userID, userID).Delete(&store.Friendship{}).Error; err != nil {
			return err
		}
		if err := tx.Where("inviter_id = ? OR used_by = ?", userID, userID).Delete(&store.FriendInvite{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", userID).Delete(&store.Geofence{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ? OR actor_id = ?", userID, userID).Delete(&store.AppNotification{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", userID).Delete(&store.SOSAlert{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", userID).Delete(&store.Subscription{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", userID).Delete(&store.Device{}).Error; err != nil {
			return err
		}
		return tx.Delete(&store.User{}, "id = ?", userID).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}
