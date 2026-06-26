package geo

import "testing"

func TestDistanceM(t *testing.T) {
	// ~111km per degree latitude
	d := DistanceM(0, 0, 1, 0)
	if d < 110000 || d > 112000 {
		t.Fatalf("unexpected distance: %f", d)
	}
}

func TestInside(t *testing.T) {
	if !Inside(39.9042, 116.4074, 39.9042, 116.4074, 200) {
		t.Fatal("expected inside")
	}
	if Inside(39.9142, 116.4074, 39.9042, 116.4074, 200) {
		t.Fatal("expected outside")
	}
}
