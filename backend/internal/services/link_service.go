package services

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"shortify/backend/internal/cache"
	"shortify/backend/internal/models"
	"shortify/backend/internal/repository"
	"shortify/backend/internal/shortcode"
)

var ErrExpired = errors.New("link has expired")

// ValidationError is returned for bad user input (maps to HTTP 400).
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

func invalid(format string, args ...any) error {
	return &ValidationError{Msg: fmt.Sprintf(format, args...)}
}

const (
	generatedCodeLength = 7
	maxURLLength        = 2048
)

type LinkService struct {
	links    *repository.LinkRepository
	clicks   *repository.ClickRepository
	cache    *cache.Cache
	baseURL  string
	baseHost string
	cacheTTL time.Duration
}

func NewLinkService(
	links *repository.LinkRepository,
	clicks *repository.ClickRepository,
	c *cache.Cache,
	baseURL string,
	cacheTTL time.Duration,
) *LinkService {
	host := ""
	if u, err := url.Parse(baseURL); err == nil {
		host = u.Host
	}
	return &LinkService{
		links:    links,
		clicks:   clicks,
		cache:    c,
		baseURL:  baseURL,
		baseHost: host,
		cacheTTL: cacheTTL,
	}
}

func (s *LinkService) Create(ctx context.Context, rawURL, alias string, expiresInHours int) (*models.Link, error) {
	target, err := s.validateURL(rawURL)
	if err != nil {
		return nil, err
	}
	if expiresInHours < 0 || expiresInHours > 8760 {
		return nil, invalid("expires_in_hours must be between 0 and 8760")
	}
	var expiresAt *time.Time
	if expiresInHours > 0 {
		t := time.Now().Add(time.Duration(expiresInHours) * time.Hour)
		expiresAt = &t
	}

	alias = strings.TrimSpace(alias)
	if alias != "" {
		if !shortcode.ValidAlias(alias) {
			return nil, invalid("alias must be 3-32 characters (letters, numbers, - or _) and not a reserved word")
		}
		link, err := s.links.Create(ctx, alias, target, expiresAt)
		if err != nil {
			return nil, err
		}
		return s.decorate(link), nil
	}

	// Random code; retry in the unlikely event of a collision.
	for i := 0; i < 5; i++ {
		code, err := shortcode.Generate(generatedCodeLength)
		if err != nil {
			return nil, err
		}
		link, err := s.links.Create(ctx, code, target, expiresAt)
		if errors.Is(err, repository.ErrCodeTaken) {
			continue
		}
		if err != nil {
			return nil, err
		}
		return s.decorate(link), nil
	}
	return nil, errors.New("could not generate a unique short code")
}

func (s *LinkService) Get(ctx context.Context, code string) (*models.Link, error) {
	link, err := s.links.GetByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	return s.decorate(link), nil
}

// Resolve returns the destination URL for a code. It checks Redis first and
// falls back to PostgreSQL. The bool reports whether it was a cache hit.
func (s *LinkService) Resolve(ctx context.Context, code string) (string, bool, error) {
	if dest, ok := s.cache.Get(ctx, code); ok {
		return dest, true, nil
	}

	link, err := s.links.GetByCode(ctx, code)
	if err != nil {
		return "", false, err
	}

	ttl := s.cacheTTL
	if link.ExpiresAt != nil {
		remaining := time.Until(*link.ExpiresAt)
		if remaining <= 0 {
			return "", false, ErrExpired
		}
		// Never let the cache outlive the link.
		if remaining < ttl {
			ttl = remaining
		}
	}
	s.cache.Set(ctx, code, link.OriginalURL, ttl)
	return link.OriginalURL, false, nil
}

func (s *LinkService) Analytics(ctx context.Context, code string, days int) (*models.Analytics, error) {
	link, err := s.links.GetByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	since := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, -(days - 1))

	clicks, unique, err := s.clicks.Summary(ctx, link.ID, since)
	if err != nil {
		return nil, err
	}
	daily, err := s.clicks.DailyCounts(ctx, link.ID, since)
	if err != nil {
		return nil, err
	}
	referrers, err := s.clicks.TopBy(ctx, repository.DimReferrer, link.ID, since)
	if err != nil {
		return nil, err
	}
	devices, err := s.clicks.TopBy(ctx, repository.DimDevice, link.ID, since)
	if err != nil {
		return nil, err
	}
	browsers, err := s.clicks.TopBy(ctx, repository.DimBrowser, link.ID, since)
	if err != nil {
		return nil, err
	}

	// Fill days with no clicks so charts have a continuous x-axis.
	perDay := make([]models.DayCount, 0, days)
	for i := 0; i < days; i++ {
		date := since.AddDate(0, 0, i).Format("2006-01-02")
		perDay = append(perDay, models.DayCount{Date: date, Count: daily[date]})
	}

	return &models.Analytics{
		Code:           link.Code,
		WindowDays:     days,
		TotalClicks:    link.ClickCount,
		ClicksInWindow: clicks,
		UniqueVisitors: unique,
		ClicksPerDay:   perDay,
		TopReferrers:   relabel(referrers, "Direct / unknown"),
		Devices:        relabel(devices, "Unknown"),
		Browsers:       relabel(browsers, "Unknown"),
	}, nil
}

func (s *LinkService) decorate(l *models.Link) *models.Link {
	l.ShortURL = s.baseURL + "/" + l.Code
	return l
}

func (s *LinkService) validateURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > maxURLLength {
		return "", invalid("url must be between 1 and %d characters", maxURLLength)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", invalid("url is not valid")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", invalid("url must start with http:// or https://")
	}
	if u.Hostname() == "" {
		return "", invalid("url must include a host")
	}
	if u.User != nil {
		return "", invalid("urls with embedded credentials are not allowed")
	}
	// Stop people from creating redirect loops back to Shortify itself.
	if s.baseHost != "" && strings.EqualFold(u.Host, s.baseHost) {
		return "", invalid("you can't shorten a Shortify link")
	}
	return u.String(), nil
}

func relabel(items []models.NameCount, empty string) []models.NameCount {
	for i := range items {
		if items[i].Name == "" {
			items[i].Name = empty
		}
	}
	return items
}
