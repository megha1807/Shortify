package analytics

import "strings"

// ParseUserAgent does a simple, dependency-free classification of the
// device type and browser. Good enough for dashboards; not exhaustive.
func ParseUserAgent(ua string) (device, browser string) {
	l := strings.ToLower(ua)
	if l == "" {
		return "Unknown", "Unknown"
	}

	switch {
	case strings.Contains(l, "bot"), strings.Contains(l, "crawler"),
		strings.Contains(l, "spider"), strings.Contains(l, "preview"),
		strings.Contains(l, "curl/"), strings.Contains(l, "wget"):
		device = "Bot"
	case strings.Contains(l, "ipad"), strings.Contains(l, "tablet"):
		device = "Tablet"
	case strings.Contains(l, "mobi"), strings.Contains(l, "iphone"), strings.Contains(l, "android"):
		device = "Mobile"
	default:
		device = "Desktop"
	}

	// Order matters: Chrome's UA also contains "Safari", Edge's contains "Chrome".
	switch {
	case strings.Contains(l, "edg/"), strings.Contains(l, "edga/"), strings.Contains(l, "edgios/"):
		browser = "Edge"
	case strings.Contains(l, "opr/"), strings.Contains(l, "opera"):
		browser = "Opera"
	case strings.Contains(l, "firefox/"), strings.Contains(l, "fxios/"):
		browser = "Firefox"
	case strings.Contains(l, "chrome/"), strings.Contains(l, "crios/"):
		browser = "Chrome"
	case strings.Contains(l, "safari/"):
		browser = "Safari"
	default:
		browser = "Other"
	}
	return device, browser
}
