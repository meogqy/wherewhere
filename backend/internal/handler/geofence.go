package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/wherewhere/backend/internal/store"
	"gorm.io/gorm"
)

func (h *Handler) ListGeofences(c *gin.Context) {
	userID, err := h.currentUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_USER"})
		return
	}
	rows, err := h.geofences.List(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"geofences": rows})
}

func (h *Handler) CreateGeofence(c *gin.Context) {
	userID, err := h.currentUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_USER"})
		return
	}
	var req struct {
		Name        string  `json:"name" binding:"required"`
		Lat         float64 `json:"lat" binding:"required"`
		Lng         float64 `json:"lng" binding:"required"`
		RadiusM     int     `json:"radius_m"`
		NotifyEnter *bool   `json:"notify_enter"`
		NotifyExit  *bool   `json:"notify_exit"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_REQUEST"})
		return
	}

	g := &store.Geofence{
		Name:    req.Name,
		Lat:     req.Lat,
		Lng:     req.Lng,
		RadiusM: req.RadiusM,
	}
	if req.NotifyEnter != nil {
		g.NotifyEnter = *req.NotifyEnter
	} else {
		g.NotifyEnter = true
	}
	if req.NotifyExit != nil {
		g.NotifyExit = *req.NotifyExit
	} else {
		g.NotifyExit = true
	}

	if err := h.geofences.Create(userID, g); err != nil {
		if errors.Is(err, store.ErrGeofenceLimit) {
			c.JSON(http.StatusForbidden, gin.H{"error": "GEOFENCE_LIMIT"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}
	c.JSON(http.StatusCreated, g)
}

func (h *Handler) UpdateGeofence(c *gin.Context) {
	userID, err := h.currentUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_USER"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_ID"})
		return
	}
	var req struct {
		Name        *string  `json:"name"`
		Lat         *float64 `json:"lat"`
		Lng         *float64 `json:"lng"`
		RadiusM     *int     `json:"radius_m"`
		NotifyEnter *bool    `json:"notify_enter"`
		NotifyExit  *bool    `json:"notify_exit"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_REQUEST"})
		return
	}
	updates := map[string]interface{}{}
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Lat != nil {
		updates["lat"] = *req.Lat
	}
	if req.Lng != nil {
		updates["lng"] = *req.Lng
	}
	if req.RadiusM != nil {
		updates["radius_m"] = *req.RadiusM
	}
	if req.NotifyEnter != nil {
		updates["notify_enter"] = *req.NotifyEnter
	}
	if req.NotifyExit != nil {
		updates["notify_exit"] = *req.NotifyExit
	}
	g, err := h.geofences.Update(userID, id, updates)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "NOT_FOUND"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}
	c.JSON(http.StatusOK, g)
}

func (h *Handler) DeleteGeofence(c *gin.Context) {
	userID, err := h.currentUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_USER"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_ID"})
		return
	}
	if err := h.geofences.Delete(userID, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "NOT_FOUND"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
