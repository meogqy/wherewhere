package products_test

import (
	"testing"

	"github.com/wherewhere/backend/internal/products"
)

func TestPlanFromProduct(t *testing.T) {
	plan, err := products.PlanFromProduct("app.wherewhere.android.yearly")
	if err != nil || plan != "yearly" {
		t.Fatalf("got %q err=%v", plan, err)
	}
	_, err = products.PlanFromProduct("unknown.sku")
	if err == nil {
		t.Fatal("expected error")
	}
}
