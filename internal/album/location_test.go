package album

import (
	"math"
	"strings"
	"testing"
)

func TestParseLocation(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantName string
		wantLat  *float64
		wantLng  *float64
		wantErr  bool
	}{
		{
			name:  "empty",
			input: "   ",
		},
		{
			name:    "plain GPS coordinates",
			input:   "3.157800, 101.711700",
			wantLat: ptrFloat(3.1578),
			wantLng: ptrFloat(101.7117),
		},
		{
			name:    "negative GPS coordinates",
			input:   "-33.8688, 151.2093",
			wantLat: ptrFloat(-33.8688),
			wantLng: ptrFloat(151.2093),
		},
		{
			name:    "out of range latitude",
			input:   "95.1234, 101.7117",
			wantErr: true,
		},
		{
			name:    "out of range longitude",
			input:   "3.1578, 185.0",
			wantErr: true,
		},
		{
			name:     "google maps place url with bang and at coords",
			input:    "https://www.google.com/maps/place/KLCC+Park/@3.1556,101.7145,17z/data=!3m1!4b1!4m6!3m5!1s0x0:0x0!8m2!3d3.1578!4d101.7117",
			wantName: "KLCC Park",
			wantLat:  ptrFloat(3.1578),
			wantLng:  ptrFloat(101.7117),
		},
		{
			name:    "google maps query url",
			input:   "https://maps.google.com/?q=3.1390,101.6869",
			wantLat: ptrFloat(3.139),
			wantLng: ptrFloat(101.6869),
		},
		{
			name:     "google maps short share link",
			input:    "https://maps.app.goo.gl/abc123XYZ",
			wantName: "https://maps.app.goo.gl/abc123XYZ",
		},
		{
			name:    "non-google url rejected",
			input:   "https://example.com/some/page",
			wantErr: true,
		},
		{
			name:     "named coordinates with parentheses",
			input:    "KLCC Park (3.157800, 101.711700)",
			wantName: "KLCC Park",
			wantLat:  ptrFloat(3.1578),
			wantLng:  ptrFloat(101.7117),
		},
		{
			name:     "plain place name",
			input:    "Grandma's House, Kuala Lumpur",
			wantName: "Grandma's House, Kuala Lumpur",
		},
		{
			name:    "too long",
			input:   strings.Repeat("a", MaxLocation+1),
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			name, lat, lng, err := ParseLocation(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ParseLocation(%q) = (%q, %v, %v, nil), want error", tc.input, name, lat, lng)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseLocation(%q) unexpected error: %v", tc.input, err)
			}
			if name != tc.wantName {
				t.Errorf("name = %q, want %q", name, tc.wantName)
			}
			if (lat == nil) != (tc.wantLat == nil) || (lng == nil) != (tc.wantLng == nil) {
				t.Fatalf("coords = (%v, %v), want (%v, %v)", lat, lng, tc.wantLat, tc.wantLng)
			}
			if lat != nil && math.Abs(*lat-*tc.wantLat) > 1e-6 {
				t.Errorf("lat = %f, want %f", *lat, *tc.wantLat)
			}
			if lng != nil && math.Abs(*lng-*tc.wantLng) > 1e-6 {
				t.Errorf("lng = %f, want %f", *lng, *tc.wantLng)
			}
		})
	}
}

func TestLocationDisplayURLAndInput(t *testing.T) {
	lat := 3.1578
	lng := 101.7117

	if got := LocationDisplay("KLCC Park", &lat, &lng); got != "KLCC Park" {
		t.Errorf("LocationDisplay named = %q", got)
	}
	if got := LocationDisplay("", &lat, &lng); got != "3.1578, 101.7117" {
		t.Errorf("LocationDisplay coords = %q", got)
	}
	if got := LocationDisplay("https://maps.app.goo.gl/abc", nil, nil); got != "View on Google Maps" {
		t.Errorf("LocationDisplay short link = %q", got)
	}

	if got := LocationMapsURL("KLCC Park", &lat, &lng); got != "https://www.google.com/maps/search/?api=1&query=3.157800,101.711700" {
		t.Errorf("LocationMapsURL coords = %q", got)
	}
	if got := LocationMapsURL("https://maps.app.goo.gl/abc", nil, nil); got != "https://maps.app.goo.gl/abc" {
		t.Errorf("LocationMapsURL short link = %q", got)
	}
	if got := LocationMapsURL("KLCC Park", nil, nil); got != "https://www.google.com/maps/search/?api=1&query=KLCC+Park" {
		t.Errorf("LocationMapsURL place name = %q", got)
	}

	if got := LocationInput("KLCC Park", &lat, &lng); got != "KLCC Park (3.157800, 101.711700)" {
		t.Errorf("LocationInput named+coords = %q", got)
	}
	if got := LocationInput("", &lat, &lng); got != "3.157800, 101.711700" {
		t.Errorf("LocationInput coords = %q", got)
	}
}

func ptrFloat(v float64) *float64 { return &v }
