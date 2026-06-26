package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const snapshotTTL = 24 * time.Hour

type LocationSnapshot struct {
	UserID      string    `json:"user_id"`
	Lat         float64   `json:"lat"`
	Lng         float64   `json:"lng"`
	AccuracyM   float32   `json:"accuracy_m,omitempty"`
	BatteryPct  int16     `json:"battery_pct,omitempty"`
	NetworkType string    `json:"network_type,omitempty"`
	Activity    string    `json:"activity,omitempty"`
	RecordedAt  time.Time `json:"recorded_at"`
}

func snapshotKey(userID uuid.UUID) string {
	return fmt.Sprintf("snapshot:%s", userID.String())
}

func SaveSnapshot(ctx context.Context, rdb *redis.Client, userID uuid.UUID, snap LocationSnapshot) error {
	snap.UserID = userID.String()
	data, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	return rdb.Set(ctx, snapshotKey(userID), data, snapshotTTL).Err()
}

func GetSnapshot(ctx context.Context, rdb *redis.Client, userID uuid.UUID) (*LocationSnapshot, error) {
	data, err := rdb.Get(ctx, snapshotKey(userID)).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var snap LocationSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return nil, err
	}
	return &snap, nil
}

// POC uses a fixed device user id stored in redis.
const POCUserKey = "poc:user_id"

func GetOrCreatePOCUserID(ctx context.Context, rdb *redis.Client) (uuid.UUID, error) {
	id, err := rdb.Get(ctx, POCUserKey).Result()
	if err == redis.Nil {
		newID := uuid.New()
		if err := rdb.Set(ctx, POCUserKey, newID.String(), 0).Err(); err != nil {
			return uuid.Nil, err
		}
		return newID, nil
	}
	if err != nil {
		return uuid.Nil, err
	}
	return uuid.Parse(id)
}
