package analytics

import "testing"

func TestParseUserAgent(t *testing.T) {
	tests := []struct {
		name        string
		ua          string
		wantDevice  string
		wantBrowser string
	}{
		{
			name:        "empty",
			ua:          "",
			wantDevice:  "Unknown",
			wantBrowser: "Unknown",
		},
		{
			name:        "curl bot",
			ua:          "curl/8.4.0",
			wantDevice:  "Bot",
			wantBrowser: "Other",
		},
		{
			name:        "desktop edge",
			ua:          "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36 Edg/120.0.0.0",
			wantDevice:  "Desktop",
			wantBrowser: "Edge",
		},
		{
			name:        "desktop firefox",
			ua:          "Mozilla/5.0 (X11; Linux x86_64; rv:121.0) Gecko/20100101 Firefox/121.0",
			wantDevice:  "Desktop",
			wantBrowser: "Firefox",
		},
		{
			name:        "desktop opera",
			ua:          "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36 OPR/106.0.0.0",
			wantDevice:  "Desktop",
			wantBrowser: "Opera",
		},
		{
			name:        "mobile safari",
			ua:          "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
			wantDevice:  "Mobile",
			wantBrowser: "Safari",
		},
		{
			name:        "tablet chrome",
			ua:          "Mozilla/5.0 (iPad; CPU OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/120.0.0.0 Mobile/15E148 Safari/604.1",
			wantDevice:  "Tablet",
			wantBrowser: "Chrome",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			device, browser := ParseUserAgent(tc.ua)
			if device != tc.wantDevice || browser != tc.wantBrowser {
				t.Errorf("ParseUserAgent() = (%q, %q), want (%q, %q)", device, browser, tc.wantDevice, tc.wantBrowser)
			}
		})
	}
}
