package appstore

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/richzw/appstore"
	"github.com/wherewhere/backend/internal/products"
)

var (
	ErrInvalidJWS     = errors.New("invalid transaction jws")
	ErrUnknownProduct = errors.New("unknown product id")
)

type VerifiedTransaction struct {
	ProductID             string
	OriginalTransactionID string
	ExpiresAt             time.Time
	Plan                  string
}

// VerifyTransactionJWS parses and verifies a StoreKit 2 signed transaction JWS.
func VerifyTransactionJWS(jws string, sandbox bool) (*VerifiedTransaction, error) {
	jws = strings.TrimSpace(jws)
	if jws == "" {
		return nil, ErrInvalidJWS
	}

	client := appstore.NewStoreClient(&appstore.StoreConfig{
		BundleID: "app.wherewhere.ios",
		Sandbox:  sandbox,
	})

	txs, err := client.ParseSignedTransactions([]string{jws})
	if err != nil || len(txs) == 0 {
		return nil, fmt.Errorf("%w: %v", ErrInvalidJWS, err)
	}

	tx := txs[0]
	plan, err := products.PlanFromProduct(tx.ProductID)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrUnknownProduct, tx.ProductID)
	}

	expires := time.Now().AddDate(0, 1, 0)
	if tx.ExpiresDate > 0 {
		expires = time.UnixMilli(tx.ExpiresDate)
	}

	return &VerifiedTransaction{
		ProductID:             tx.ProductID,
		OriginalTransactionID: tx.OriginalTransactionId,
		ExpiresAt:             expires,
		Plan:                  plan,
	}, nil
}
