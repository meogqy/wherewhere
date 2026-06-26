package play

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/wherewhere/backend/internal/products"
	"google.golang.org/api/androidpublisher/v3"
	"google.golang.org/api/option"
)

var ErrInvalidPurchase = errors.New("invalid play purchase")
var ErrNotConfigured = errors.New("play api not configured")

type VerifiedSubscription struct {
	ProductID  string
	ExternalID string
	ExpiresAt  time.Time
	Plan       string
}

// VerifySubscription validates a Play subscription purchase token via Google Play Developer API.
func VerifySubscription(ctx context.Context, credentialsPath, packageName, productID, purchaseToken string) (*VerifiedSubscription, error) {
	if credentialsPath == "" {
		return nil, ErrNotConfigured
	}
	if packageName == "" || productID == "" || purchaseToken == "" {
		return nil, ErrInvalidPurchase
	}

	plan, err := products.PlanFromProduct(productID)
	if err != nil {
		return nil, err
	}

	svc, err := androidpublisher.NewService(ctx, option.WithCredentialsFile(credentialsPath))
	if err != nil {
		return nil, fmt.Errorf("play service: %w", err)
	}

	sub, err := svc.Purchases.Subscriptions.Get(packageName, productID, purchaseToken).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPurchase, err)
	}

	if sub.PaymentState == nil || *sub.PaymentState != 1 {
		return nil, ErrInvalidPurchase
	}
	if sub.ExpiryTimeMillis <= 0 {
		return nil, ErrInvalidPurchase
	}

	expires := time.UnixMilli(sub.ExpiryTimeMillis)
	if expires.Before(time.Now()) {
		return nil, ErrInvalidPurchase
	}

	externalID := purchaseToken
	if sub.OrderId != "" {
		externalID = sub.OrderId
	}

	return &VerifiedSubscription{
		ProductID:  productID,
		ExternalID: externalID,
		ExpiresAt:  expires,
		Plan:       plan,
	}, nil
}

// ParseExpiryMillis helper for tests.
func ParseExpiryMillis(ms string) (time.Time, error) {
	v, err := strconv.ParseInt(ms, 10, 64)
	if err != nil {
		return time.Time{}, err
	}
	return time.UnixMilli(v), nil
}
