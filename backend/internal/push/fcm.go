package push

import (
	"context"
	"log"
	"sync"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"
)

type fcmSender struct {
	client  *messaging.Client
	enabled bool
	once    sync.Once
	initErr error
	creds   string
}

func newFCM(cfg FCMConfig) *fcmSender {
	if cfg.CredentialsPath == "" {
		return &fcmSender{enabled: false}
	}
	log.Println("push: FCM configured")
	return &fcmSender{enabled: true, creds: cfg.CredentialsPath}
}

func (s *fcmSender) clientOrInit(ctx context.Context) *messaging.Client {
	if !s.enabled {
		return nil
	}
	s.once.Do(func() {
		app, err := firebase.NewApp(ctx, nil, option.WithCredentialsFile(s.creds))
		if err != nil {
			s.initErr = err
			return
		}
		s.client, s.initErr = app.Messaging(ctx)
	})
	if s.initErr != nil {
		log.Printf("push: fcm init error: %v", s.initErr)
		return nil
	}
	return s.client
}

func (s *fcmSender) send(ctx context.Context, token, title, body string, data map[string]string) {
	client := s.clientOrInit(ctx)
	if client == nil || token == "" {
		return
	}
	msg := &messaging.Message{
		Token: token,
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		Data: data,
		Android: &messaging.AndroidConfig{
			Priority: "high",
		},
		APNS: &messaging.APNSConfig{
			Payload: &messaging.APNSPayload{
				Aps: &messaging.Aps{
					Sound: "default",
				},
			},
		},
	}
	if _, err := client.Send(ctx, msg); err != nil {
		if len(token) >= 8 {
			log.Printf("push: fcm rejected token=%s… err=%v", token[:8], err)
		} else {
			log.Printf("push: fcm send error: %v", err)
		}
	}
}
