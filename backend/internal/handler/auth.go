package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/wherewhere/backend/internal/auth"
	"github.com/wherewhere/backend/internal/middleware"
	"github.com/wherewhere/backend/internal/store"
	"gorm.io/gorm"
)

func (h *Handler) Health(c *gin.Context) {
	checks := gin.H{}
	status := "ok"
	code := http.StatusOK

	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	sqlDB, err := h.db.DB()
	if err != nil || sqlDB.PingContext(ctx) != nil {
		checks["postgres"] = "fail"
		status = "degraded"
		code = http.StatusServiceUnavailable
	} else {
		checks["postgres"] = "ok"
	}

	if err := h.redis.Ping(ctx).Err(); err != nil {
		checks["redis"] = "fail"
		status = "degraded"
		code = http.StatusServiceUnavailable
	} else {
		checks["redis"] = "ok"
	}

	c.JSON(code, gin.H{
		"status": status,
		"env":    h.cfg.Env,
		"checks": checks,
	})
}

func (h *Handler) Register(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
		Nickname string `json:"nickname"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_REQUEST"})
		return
	}

	email, err := auth.NormalizeEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_EMAIL"})
		return
	}
	if err := auth.ValidatePassword(req.Password); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "WEAK_PASSWORD"})
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "WEAK_PASSWORD"})
		return
	}

	nickname := strings.TrimSpace(req.Nickname)
	if nickname == "" {
		nickname = auth.NicknameFromEmail(email)
	}

	var existing store.User
	if err := h.db.Where("email = ?", email).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "EMAIL_TAKEN"})
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}

	user := store.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: hash,
		Nickname:     nickname,
	}
	if err := h.db.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}

	h.writeAuthResponse(c, &user, true)
}

func (h *Handler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_REQUEST"})
		return
	}

	email, err := auth.NormalizeEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "INVALID_CREDENTIALS"})
		return
	}

	var user store.User
	if err := h.db.Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "INVALID_CREDENTIALS"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}

	if err := auth.CheckPassword(user.PasswordHash, req.Password); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "INVALID_CREDENTIALS"})
		return
	}

	h.writeAuthResponse(c, &user, false)
}

func (h *Handler) GetMe(c *gin.Context) {
	userID := c.GetString(middleware.ContextUserID)
	var user store.User
	if err := h.db.Where("id = ?", userID).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "USER_NOT_FOUND"})
		return
	}
	c.JSON(http.StatusOK, userPublicJSON(&user, false))
}

func (h *Handler) writeAuthResponse(c *gin.Context, user *store.User, isNew bool) {
	token, err := h.issueToken(user.ID.String())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}

	body := gin.H{
		"access_token": token,
		"expires_in":   7200,
		"user":         userPublicJSON(user, isNew),
	}
	c.JSON(http.StatusOK, body)
}

func userPublicJSON(user *store.User, isNew bool) gin.H {
	return gin.H{
		"id":       user.ID,
		"email":    user.Email,
		"nickname": user.Nickname,
		"is_new":   isNew,
	}
}
