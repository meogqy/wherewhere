package handler

import (
	"errors"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	appstorepkg "github.com/wherewhere/backend/internal/appstore"
	playpkg "github.com/wherewhere/backend/internal/play"
)

func (h *Handler) RegisterDevice(c *gin.Context) {
	userID, err := h.currentUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_USER"})
		return
	}
	var req struct {
		Platform   string `json:"platform" binding:"required"`
		PushToken  string `json:"push_token" binding:"required"`
		AppVersion string `json:"app_version"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_REQUEST"})
		return
	}
	switch req.Platform {
	case "ios", "android":
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_PLATFORM"})
		return
	}
	device, err := h.devices.Register(userID, req.Platform, req.PushToken, req.AppVersion)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": device.ID, "ok": true})
}

func (h *Handler) GetSubscription(c *gin.Context) {
	userID, err := h.currentUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_USER"})
		return
	}
	sub, ent := h.subscriptions.Status(userID)
	resp := gin.H{"entitlements": ent}
	if sub != nil {
		resp["subscription"] = gin.H{
			"plan":       sub.Plan,
			"expires_at": sub.ExpiresAt,
			"store":      sub.Store,
		}
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) VerifySubscription(c *gin.Context) {
	userID, err := h.currentUserID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_USER"})
		return
	}
	var req struct {
		Dev            bool   `json:"dev"`
		Plan           string `json:"plan"`
		Platform       string `json:"platform"`
		TransactionJWS string `json:"transaction_jws"`
		PurchaseToken  string `json:"purchase_token"`
		ProductID      string `json:"product_id"`
		PackageName    string `json:"package_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_REQUEST"})
		return
	}

	if req.Dev {
		if h.cfg.Env == "production" && os.Getenv("ALLOW_DEV_SUBSCRIPTION") != "true" {
			c.JSON(http.StatusForbidden, gin.H{"error": "DEV_NOT_ALLOWED"})
			return
		}
		sub, err := h.subscriptions.GrantDev(userID, req.Plan, 365)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"ok":           true,
			"expires_at":   sub.ExpiresAt,
			"entitlements": h.subscriptions.Entitlements(userID),
		})
		return
	}

	platform := strings.ToLower(strings.TrimSpace(req.Platform))
	switch {
	case req.TransactionJWS != "" || platform == "ios":
		h.verifyAppStore(c, userID, req.TransactionJWS)
	case req.PurchaseToken != "" || platform == "android":
		h.verifyPlayStore(c, userID, req.ProductID, req.PurchaseToken, req.PackageName)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "TRANSACTION_REQUIRED"})
	}
}

func (h *Handler) verifyAppStore(c *gin.Context, userID uuid.UUID, jws string) {
	if jws == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "TRANSACTION_REQUIRED"})
		return
	}
	verified, err := appstorepkg.VerifyTransactionJWS(jws, h.cfg.AppStoreSandbox)
	if err != nil {
		if errors.Is(err, appstorepkg.ErrInvalidJWS) || errors.Is(err, appstorepkg.ErrUnknownProduct) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_TRANSACTION"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}
	sub, err := h.subscriptions.UpsertFromStore(
		userID, "app_store", verified.Plan, verified.OriginalTransactionID, verified.ExpiresAt,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"ok":           true,
		"expires_at":   sub.ExpiresAt,
		"plan":         sub.Plan,
		"store":        sub.Store,
		"entitlements": h.subscriptions.Entitlements(userID),
	})
}

func (h *Handler) verifyPlayStore(c *gin.Context, userID uuid.UUID, productID, purchaseToken, packageName string) {
	if purchaseToken == "" || productID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "TRANSACTION_REQUIRED"})
		return
	}
	if packageName == "" {
		packageName = h.cfg.PlayPackageName
	}
	creds := h.googleServiceAccountPath()
	if creds == "" {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "PLAY_NOT_CONFIGURED"})
		return
	}

	verified, err := playpkg.VerifySubscription(
		c.Request.Context(), creds, packageName, productID, purchaseToken,
	)
	if err != nil {
		if errors.Is(err, playpkg.ErrInvalidPurchase) || errors.Is(err, playpkg.ErrNotConfigured) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_TRANSACTION"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}

	sub, err := h.subscriptions.UpsertFromStore(
		userID, "play_store", verified.Plan, verified.ExternalID, verified.ExpiresAt,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"ok":           true,
		"expires_at":   sub.ExpiresAt,
		"plan":         sub.Plan,
		"store":        sub.Store,
		"entitlements": h.subscriptions.Entitlements(userID),
	})
}

func (h *Handler) googleServiceAccountPath() string {
	if h.cfg.GoogleServiceAccountPath != "" {
		return h.cfg.GoogleServiceAccountPath
	}
	return h.cfg.FCMCredentialsPath
}
