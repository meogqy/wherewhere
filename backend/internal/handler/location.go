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

type locationPointInput struct {
	Lat         float64   `json:"lat" binding:"required"`
	Lng         float64   `json:"lng" binding:"required"`
	AccuracyM   float32   `json:"accuracy_m"`
	BatteryPct  int16     `json:"battery_pct"`
	NetworkType string    `json:"network_type"`
	Activity    string    `json:"activity"`
	RecordedAt  time.Time `json:"recorded_at" binding:"required"`
}

type batchLocationRequest struct {
	Points []locationPointInput `json:"points" binding:"required,max=50,dive"`
}

func (h *Handler) UploadLocations(c *gin.Context) {
	userIDStr := c.GetString(middleware.ContextUserID)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_USER"})
		return
	}
	h.ingestLocations(c, userID)
}

func (h *Handler) POCUploadLocations(c *gin.Context) {
	userID, err := store.GetOrCreatePOCUserID(c.Request.Context(), h.redis)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}
	h.ingestLocations(c, userID)
}

func (h *Handler) ingestLocations(c *gin.Context, userID uuid.UUID) {
	var req batchLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_REQUEST", "detail": err.Error()})
		return
	}
	if len(req.Points) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "EMPTY_BATCH"})
		return
	}

	last := req.Points[0]
	for _, p := range req.Points[1:] {
		if p.RecordedAt.After(last.RecordedAt) {
			last = p
		}
	}

	snap := store.LocationSnapshot{
		Lat:         last.Lat,
		Lng:         last.Lng,
		AccuracyM:   last.AccuracyM,
		BatteryPct:  last.BatteryPct,
		NetworkType: last.NetworkType,
		Activity:    last.Activity,
		RecordedAt:  last.RecordedAt,
	}
	if err := store.SaveSnapshot(c.Request.Context(), h.redis, userID, snap); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}

	go func() {
		_ = h.geofences.CheckAndNotify(c.Request.Context(), userID, last.Lat, last.Lng, h.friends, h.notifyPush)
	}()

	c.JSON(http.StatusOK, gin.H{
		"ok":          true,
		"accepted":    len(req.Points),
		"user_id":     userID.String(),
		"recorded_at": last.RecordedAt,
	})
}

func (h *Handler) GetFriendLocation(c *gin.Context) {
	viewerID, err := h.currentUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_USER"})
		return
	}

	friendID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_ID"})
		return
	}

	friendship, err := h.friends.GetFriendship(viewerID, friendID)
	if err != nil {
		if errors.Is(err, store.ErrNotFriend) {
			c.JSON(http.StatusForbidden, gin.H{"error": "NOT_FRIEND"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}

	sharing := h.friends.IsSharing(friendship, friendID)
	if !sharing {
		c.JSON(http.StatusOK, gin.H{
			"user_id":    friendID.String(),
			"is_paused":  true,
			"is_sharing": false,
		})
		return
	}

	snap, err := store.GetSnapshot(c.Request.Context(), h.redis, friendID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}
	if snap == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "LOCATION_NOT_FOUND"})
		return
	}

	staleness := int(time.Since(snap.RecordedAt).Seconds())
	c.JSON(http.StatusOK, gin.H{
		"user_id":       friendID.String(),
		"lat":           snap.Lat,
		"lng":           snap.Lng,
		"accuracy_m":    snap.AccuracyM,
		"battery_pct":   snap.BatteryPct,
		"network_type":  snap.NetworkType,
		"activity":      snap.Activity,
		"recorded_at":   snap.RecordedAt,
		"staleness_sec": staleness,
		"is_paused":     false,
		"is_sharing":    true,
	})
}

func (h *Handler) POCSnapshot(c *gin.Context) {
	userID, err := store.GetOrCreatePOCUserID(c.Request.Context(), h.redis)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}
	snap, err := store.GetSnapshot(c.Request.Context(), h.redis, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}
	if snap == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "LOCATION_NOT_FOUND"})
		return
	}
	c.JSON(http.StatusOK, snap)
}
