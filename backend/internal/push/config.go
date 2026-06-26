package push

// Target is a device push endpoint keyed by platform.
type Target struct {
	Platform string
	Token    string
}

// Config holds optional APNs and FCM credentials (from environment variables).
type Config struct {
	APNS APNsConfig
	FCM  FCMConfig
}

type APNsConfig struct {
	KeyPath    string
	KeyID      string
	TeamID     string
	Topic      string
	Production bool
}

type FCMConfig struct {
	CredentialsPath string
}
