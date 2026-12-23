package utils

import "testing"

func TestHaversineKm(t *testing.T) {
	// Same point should be 0
	if d := HaversineKm(-6.2088, 106.8456, -6.2088, 106.8456); d != 0 {
		t.Fatalf("expected 0 km, got %v", d)
	}

	// Jakarta to Bandung (~115-125 km straight line)
	d := HaversineKm(-6.2088, 106.8456, -6.9175, 107.6191)
	if d < 100 || d > 140 {
		t.Fatalf("unexpected Jakarta-Bandung distance: %v km", d)
	}
}

func TestEstimateTravelMinutes(t *testing.T) {
	if m := EstimateTravelMinutes(0); m != 1 {
		t.Fatalf("expected 1 min for 0 km, got %d", m)
	}
	if m := EstimateTravelMinutes(35); m != 60 {
		t.Fatalf("expected 60 min for 35 km, got %d", m)
	}
}
