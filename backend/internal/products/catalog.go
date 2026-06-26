package products

import "errors"

var ErrUnknownProduct = errors.New("unknown product id")

// PlanFromProduct maps App Store / Play product IDs to internal plan names.
func PlanFromProduct(productID string) (string, error) {
	switch productID {
	case "app.wherewhere.ios.monthly", "app.wherewhere.android.monthly":
		return "monthly", nil
	case "app.wherewhere.ios.yearly", "app.wherewhere.android.yearly":
		return "yearly", nil
	default:
		return "", ErrUnknownProduct
	}
}
