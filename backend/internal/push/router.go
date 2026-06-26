package push

import (
	"context"
	"log"
	"strings"
)

// Router dispatches push notifications to APNs (iOS) and FCM (Android).
type Router struct {
	apns *apnsSender
	fcm  *fcmSender
}

func NewRouter(cfg Config) *Router {
	r := &Router{
		apns: newAPNS(cfg.APNS),
		fcm:  newFCM(cfg.FCM),
	}
	if !r.apns.enabled && !r.fcm.enabled {
		log.Println("push: no providers configured; remote push disabled (in-app notifications still work)")
	}
	return r
}

func (r *Router) SendToTargets(ctx context.Context, targets []Target, title, body string, data map[string]string) {
	for _, t := range targets {
		if t.Token == "" {
			continue
		}
		switch strings.ToLower(t.Platform) {
		case "ios", "apple":
			r.apns.send(ctx, t.Token, title, body, data)
		case "android":
			r.fcm.send(ctx, t.Token, title, body, data)
		default:
			log.Printf("push: unknown platform %q", t.Platform)
		}
	}
}
