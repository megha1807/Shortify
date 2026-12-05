package analytics

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"net/url"
	"strings"
	"sync"
	"time"

	"shortify/backend/internal/models"
	"shortify/backend/internal/repository"
)

type ClickEvent struct {
	Code      string
	Referrer  string
	UserAgent string
	IP        string
	At        time.Time
}

// Recorder takes click events from the redirect handler and writes them to
// the database in the background, so redirects stay fast.
type Recorder struct {
	clicks  *repository.ClickRepository
	salt    string
	workers int
	events  chan ClickEvent
	wg      sync.WaitGroup
}

func NewRecorder(clicks *repository.ClickRepository, salt string, buffer, workers int) *Recorder {
	return &Recorder{
		clicks:  clicks,
		salt:    salt,
		workers: workers,
		events:  make(chan ClickEvent, buffer),
	}
}

func (r *Recorder) Start() {
	for i := 0; i < r.workers; i++ {
		r.wg.Add(1)
		go r.run()
	}
}

// Record never blocks. If the queue is full the click is dropped rather than
// slowing down the redirect.
func (r *Recorder) Record(e ClickEvent) {
	select {
	case r.events <- e:
	default:
		log.Println("analytics: queue full, dropping click")
	}
}

// Stop drains the queue and waits for workers to finish. Call it only after
// the HTTP server has stopped, so nothing sends on a closed channel.
func (r *Recorder) Stop() {
	close(r.events)
	r.wg.Wait()
}

func (r *Recorder) run() {
	defer r.wg.Done()
	for e := range r.events {
		r.store(e)
	}
}

func (r *Recorder) store(e ClickEvent) {
	device, browser := ParseUserAgent(e.UserAgent)
	click := models.Click{
		ClickedAt: e.At,
		Referrer:  referrerHost(e.Referrer),
		Device:    device,
		Browser:   browser,
		IPHash:    r.hashIP(e.IP),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := r.clicks.Record(ctx, e.Code, click); err != nil {
		log.Printf("analytics: record click for %s: %v", e.Code, err)
	}
}

// We store a salted hash instead of the raw IP: enough to count unique
// visitors without keeping personal data.
func (r *Recorder) hashIP(ip string) string {
	sum := sha256.Sum256([]byte(r.salt + "|" + ip))
	return hex.EncodeToString(sum[:8])
}

func referrerHost(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}
