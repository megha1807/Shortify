package models

import "time"

type Link struct {
	ID          int64      `json:"-"`
	Code        string     `json:"code"`
	ShortURL    string     `json:"short_url"`
	OriginalURL string     `json:"original_url"`
	ClickCount  int64      `json:"click_count"`
	ExpiresAt   *time.Time `json:"expires_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

type Click struct {
	ClickedAt time.Time
	Referrer  string
	Device    string
	Browser   string
	IPHash    string
}

type NameCount struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type DayCount struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

type Analytics struct {
	Code           string      `json:"code"`
	WindowDays     int         `json:"window_days"`
	TotalClicks    int64       `json:"total_clicks"`
	ClicksInWindow int64       `json:"clicks_in_window"`
	UniqueVisitors int64       `json:"unique_visitors"`
	ClicksPerDay   []DayCount  `json:"clicks_per_day"`
	TopReferrers   []NameCount `json:"top_referrers"`
	Devices        []NameCount `json:"devices"`
	Browsers       []NameCount `json:"browsers"`
}
