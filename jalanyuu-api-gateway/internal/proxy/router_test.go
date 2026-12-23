package proxy

import "testing"

func TestResolveService(t *testing.T) {
	tests := []struct {
		path    string
		want    ServiceKey
		wantOK  bool
	}{
		{"/api/v1/auth/login", ServiceAuth, true},
		{"/api/v1/auth/me", ServiceAuth, true},
		{"/api/v1/categories", ServiceDestination, true},
		{"/api/v1/categories/restoran/offering-schema", ServiceDestination, true},
		{"/api/v1/maps/nearby", ServiceDestination, true},
		{"/api/v1/destinations", ServiceDestination, true},
		{"/api/v1/destinations/12", ServiceDestination, true},
		{"/api/v1/destinations/12/offerings", ServiceDestination, true},
		{"/api/v1/destinations/12/condition", ServiceDestination, true},
		{"/api/v1/owner/destinations/12/offerings/bulk", ServiceDestination, true},
		{"/api/v1/destinations/12/gallery", ServiceEngagement, true},
		{"/api/v1/destinations/12/reviews", ServiceEngagement, true},
		{"/api/v1/saved-destinations", ServiceEngagement, true},
		{"/api/v1/trips/start", ServiceEngagement, true},
		{"/api/v1/reports", ServiceEngagement, true},
		{"/api/v1/owner/reviews/5/reply", ServiceEngagement, true},
		{"/api/v1/geo/geocode", ServiceGeo, true},
		{"/api/v1/geo/reverse", ServiceGeo, true},
		{"/api/v1/geofences/check", ServiceGeo, true},
		{"/api/v1/geofences/events/me", ServiceGeo, true},
		{"/api/v1/owner/geofences/3", ServiceGeo, true},
		{"/api/v1/owner-claims", ServiceGovernance, true},
		{"/api/v1/admin/owner-claims/1", ServiceGovernance, true},
		{"/api/v1/admin/categories", ServiceGovernance, true},
		{"/unknown/path", "", false},
	}

	for _, tc := range tests {
		got, ok := ResolveService(tc.path)
		if ok != tc.wantOK || got != tc.want {
			t.Fatalf("ResolveService(%q) = (%q, %v), want (%q, %v)", tc.path, got, ok, tc.want, tc.wantOK)
		}
	}
}
