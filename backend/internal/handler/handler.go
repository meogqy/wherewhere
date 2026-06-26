package handler

import (
	"context"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/wherewhere/backend/internal/config"
	"github.com/wherewhere/backend/internal/push"
	"github.com/wherewhere/backend/internal/store"
	"gorm.io/gorm"
)

type Handler struct {
	cfg           *config.Config
	db            *gorm.DB
	redis         *redis.Client
	friends       *store.FriendStore
	geofences     *store.GeofenceStore
	notifications *store.NotificationStore
	subscriptions *store.SubscriptionStore
	devices       *store.DeviceStore
	sos           *store.SOSStore
	push          *push.Router
}

func New(cfg *config.Config, db *gorm.DB, redis *redis.Client) *Handler {
	subs := store.NewSubscriptionStore(db)
	friends := store.NewFriendStore(db, subs)
	notifications := store.NewNotificationStore(db)
	pushRouter := push.NewRouter(push.Config{
		APNS: push.APNsConfig{
			KeyPath:    cfg.APNSKeyPath,
			KeyID:      cfg.APNSKeyID,
			TeamID:     cfg.APNSTeamID,
			Topic:      cfg.APNSTopic,
			Production: cfg.APNSProduction,
		},
		FCM: push.FCMConfig{
			CredentialsPath: cfg.FCMCredentialsPath,
		},
	})

	h := &Handler{
		cfg:           cfg,
		db:            db,
		redis:         redis,
		friends:       friends,
		geofences:     store.NewGeofenceStore(db, redis, subs),
		notifications: notifications,
		subscriptions: subs,
		devices:       store.NewDeviceStore(db),
		push:          pushRouter,
	}
	h.sos = store.NewSOSStore(db, friends, notifications)
	h.sos.SetNotifyHook(h.notifyPush)
	return h
}

func (h *Handler) notifyPush(recipientID uuid.UUID, title, body, nType string) {
	targets := h.devices.PushTargets(recipientID)
	pushTargets := make([]push.Target, 0, len(targets))
	for _, t := range targets {
		pushTargets = append(pushTargets, push.Target{Platform: t.Platform, Token: t.Token})
	}
	h.push.SendToTargets(context.Background(), pushTargets, title, body, map[string]string{
		"type": nType,
	})
}
