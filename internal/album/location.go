package album

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

const MaxLocation = 250

var (
	reBangCoords  = regexp.MustCompile(`!3d(-?\d+(?:\.\d+)?)!4d(-?\d+(?:\.\d+)?)`)
	reAtCoords    = regexp.MustCompile(`@(-?\d+(?:\.\d+)?),(-?\d+(?:\.\d+)?)`)
	rePlainCoords = regexp.MustCompile(`^\(?\s*(-?\d+(?:\.\d+)?)\s*[, ]\s*(-?\d+(?:\.\d+)?)\s*\)?$`)
	reNamedCoords = regexp.MustCompile(`^(.+?)\s*(?:\(|@)\s*(-?\d+(?:\.\d+)?)\s*,\s*(-?\d+(?:\.\d+)?)\s*\)?$`)
)

// ParseLocation parses an optional location input: a Google Maps URL,
// GPS coordinates ("lat, lng"), "Place Name (lat, lng)", or a plain place name.
func ParseLocation(raw string) (name string, lat, lng *float64, err error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil, nil, nil
	}
	if utf8.RuneCountInString(trimmed) > MaxLocation {
		return "", nil, nil, &ValidationError{
			Field:   "location",
			Message: fmt.Sprintf("Keep the location under %d characters.", MaxLocation),
		}
	}

	// 1. Plain coordinates: "3.1390, 101.6869"
	if m := rePlainCoords.FindStringSubmatch(trimmed); m != nil {
		if la, lo, ok := parseValidLatLng(m[1], m[2]); ok {
			return "", &la, &lo, nil
		}
		return "", nil, nil, &ValidationError{
			Field:   "location",
			Message: "GPS coordinates must be valid latitude (-90 to 90) and longitude (-180 to 180).",
		}
	}

	// 2. Google Maps URL
	if strings.HasPrefix(strings.ToLower(trimmed), "http://") || strings.HasPrefix(strings.ToLower(trimmed), "https://") {
		u, parseErr := url.Parse(trimmed)
		if parseErr != nil || u.Host == "" {
			return "", nil, nil, &ValidationError{
				Field:   "location",
				Message: "That location link doesn't look valid.",
			}
		}
		placeName := extractGoogleMapsPlaceName(u)
		if la, lo, ok := extractGoogleMapsCoords(trimmed, u); ok {
			return placeName, &la, &lo, nil
		}
		if isGoogleMapsHost(u.Host) {
			return trimmed, nil, nil, nil
		}
		return "", nil, nil, &ValidationError{
			Field:   "location",
			Message: "Use a Google Maps link, GPS coordinates, or a place name.",
		}
	}

	// 3. Place name with coordinates: "KLCC Park (3.1578, 101.7117)" or "KLCC Park @ 3.1578, 101.7117"
	if m := reNamedCoords.FindStringSubmatch(trimmed); m != nil {
		if la, lo, ok := parseValidLatLng(m[2], m[3]); ok {
			return strings.TrimSpace(m[1]), &la, &lo, nil
		}
	}

	// 4. Plain place name
	return trimmed, nil, nil, nil
}

func parseValidLatLng(latStr, lngStr string) (float64, float64, bool) {
	la, err1 := strconv.ParseFloat(strings.TrimSpace(latStr), 64)
	lo, err2 := strconv.ParseFloat(strings.TrimSpace(lngStr), 64)
	if err1 != nil || err2 != nil || math.IsNaN(la) || math.IsInf(la, 0) || math.IsNaN(lo) || math.IsInf(lo, 0) {
		return 0, 0, false
	}
	if la < -90 || la > 90 || lo < -180 || lo > 180 {
		return 0, 0, false
	}
	return la, lo, true
}

func isGoogleMapsHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if idx := strings.IndexByte(h, ':'); idx >= 0 {
		h = h[:idx]
	}
	return h == "maps.app.goo.gl" ||
		h == "goo.gl" ||
		h == "maps.google.com" ||
		h == "google.com" ||
		strings.HasSuffix(h, ".google.com") ||
		strings.HasPrefix(h, "maps.google.")
}

func extractGoogleMapsCoords(raw string, u *url.URL) (float64, float64, bool) {
	// Prefer exact pin coordinates (!3d<lat>!4d<lng>) over viewport center (@lat,lng).
	if m := reBangCoords.FindStringSubmatch(raw); m != nil {
		if la, lo, ok := parseValidLatLng(m[1], m[2]); ok {
			return la, lo, true
		}
	}
	if m := reAtCoords.FindStringSubmatch(raw); m != nil {
		if la, lo, ok := parseValidLatLng(m[1], m[2]); ok {
			return la, lo, true
		}
	}
	q := u.Query()
	for _, key := range []string{"q", "query", "ll", "center", "destination"} {
		val := strings.TrimSpace(q.Get(key))
		if m := rePlainCoords.FindStringSubmatch(val); m != nil {
			if la, lo, ok := parseValidLatLng(m[1], m[2]); ok {
				return la, lo, true
			}
		}
	}
	return 0, 0, false
}

func extractGoogleMapsPlaceName(u *url.URL) string {
	// /maps/place/KLCC+Park/@3.1556,101.7145,17z
	const prefix = "/maps/place/"
	idx := strings.Index(u.Path, prefix)
	if idx < 0 {
		return ""
	}
	rest := u.Path[idx+len(prefix):]
	if slash := strings.IndexByte(rest, '/'); slash >= 0 {
		rest = rest[:slash]
	}
	decoded, err := url.PathUnescape(strings.ReplaceAll(rest, "+", " "))
	if err != nil {
		return ""
	}
	decoded = strings.TrimSpace(decoded)
	if rePlainCoords.MatchString(decoded) {
		return ""
	}
	return decoded
}

// LocationDisplay returns the human-readable label shown in the photo viewer.
func LocationDisplay(name string, lat, lng *float64) string {
	name = strings.TrimSpace(name)
	if name != "" {
		if strings.HasPrefix(strings.ToLower(name), "http://") || strings.HasPrefix(strings.ToLower(name), "https://") {
			return "View on Google Maps"
		}
		return name
	}
	if lat != nil && lng != nil {
		return fmt.Sprintf("%.4f, %.4f", *lat, *lng)
	}
	return ""
}

// LocationMapsURL returns a clickable Google Maps URL for the location, or "".
func LocationMapsURL(name string, lat, lng *float64) string {
	if lat != nil && lng != nil {
		return fmt.Sprintf("https://www.google.com/maps/search/?api=1&query=%.6f,%.6f", *lat, *lng)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	lower := strings.ToLower(name)
	if strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "http://") {
		if u, err := url.Parse(name); err == nil && isGoogleMapsHost(u.Host) {
			return name
		}
		return ""
	}
	return "https://www.google.com/maps/search/?api=1&query=" + url.QueryEscape(name)
}

// LocationInput formats the stored location back into an editable form value.
func LocationInput(name string, lat, lng *float64) string {
	name = strings.TrimSpace(name)
	if name != "" && lat != nil && lng != nil {
		return fmt.Sprintf("%s (%.6f, %.6f)", name, *lat, *lng)
	}
	if name != "" {
		return name
	}
	if lat != nil && lng != nil {
		return fmt.Sprintf("%.6f, %.6f", *lat, *lng)
	}
	return ""
}
