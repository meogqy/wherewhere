package push

import (
	"context"
	"log"

	"github.com/sideshow/apns2"
	"github.com/sideshow/apns2/payload"
	"github.com/sideshow/apns2/token"
)

type apnsSender struct {
	client  *apns2.Client
	topic   string
	enabled bool
}

func newAPNS(cfg APNsConfig) *apnsSender {
	if cfg.KeyPath == "" || cfg.KeyID == "" || cfg.TeamID == "" || cfg.Topic == "" {
		return &apnsSender{enabled: false}
	}
	authKey, err := token.AuthKeyFromFile(cfg.KeyPath)
	if err != nil {
		log.Printf("push: failed to load APNs key: %v", err)
		return &apnsSender{enabled: false}
	}
	t := &token.Token{
		AuthKey: authKey,
		KeyID:   cfg.KeyID,
		TeamID:  cfg.TeamID,
	}
	client := apns2.NewTokenClient(t)
	if cfg.Production {
		client = client.Production()
	} else {
		client = client.Development()
	}
	log.Println("push: APNs enabled")
	return &apnsSender{client: client, topic: cfg.Topic, enabled: true}
}

func (s *apnsSender) send(ctx context.Context, deviceToken, title, body string, custom map[string]string) {
	if !s.enabled || deviceToken == "" {
		return
	}
	p := payload.NewPayload().AlertTitle(title).AlertBody(body).Sound("default")
	for k, v := range custom {
		p.Custom(k, v)
	}
	n := &apns2.Notification{
		DeviceToken: deviceToken,
		Topic:       s.topic,
		Payload:     p,
	}
	res, err := s.client.PushWithContext(ctx, n)
	if err != nil {
		log.Printf("push: apns send error: %v", err)
		return
	}
	if res.StatusCode != 200 {
		reason := res.Reason
		if len(deviceToken) >= 8 {
			log.Printf("push: apns rejected token=%s… status=%d reason=%s", deviceToken[:8], res.StatusCode, reason)
		}
	}
}
