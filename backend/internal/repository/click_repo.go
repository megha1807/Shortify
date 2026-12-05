package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"shortify/backend/internal/models"
)

type Dimension string

const (
	DimReferrer Dimension = "referrer"
	DimDevice   Dimension = "device"
	DimBrowser  Dimension = "browser"
)

// Whitelist so a column name is never built from user input.
var dimensionColumns = map[Dimension]string{
	DimReferrer: "referrer",
	DimDevice:   "device",
	DimBrowser:  "browser",
}

type ClickRepository struct {
	db *pgxpool.Pool
}

func NewClickRepository(db *pgxpool.Pool) *ClickRepository {
	return &ClickRepository{db: db}
}

// Record stores one click and bumps the link's counter in a single transaction.
func (r *ClickRepository) Record(ctx context.Context, code string, c models.Click) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit

	tag, err := tx.Exec(ctx, `
		INSERT INTO clicks (link_id, clicked_at, referrer, device, browser, ip_hash)
		SELECT id, $2::timestamptz, $3::text, $4::text, $5::text, $6::text
		FROM links WHERE code = $1`,
		code, c.ClickedAt, c.Referrer, c.Device, c.Browser, c.IPHash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return nil // link no longer exists
	}
	if _, err := tx.Exec(ctx, `UPDATE links SET click_count = click_count + 1 WHERE code = $1`, code); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Summary returns total clicks and distinct visitors since the given time.
func (r *ClickRepository) Summary(ctx context.Context, linkID int64, since time.Time) (clicks, unique int64, err error) {
	err = r.db.QueryRow(ctx, `
		SELECT COUNT(*), COUNT(DISTINCT ip_hash)
		FROM clicks WHERE link_id = $1 AND clicked_at >= $2`, linkID, since,
	).Scan(&clicks, &unique)
	return clicks, unique, err
}

// DailyCounts returns clicks per UTC day, keyed by "YYYY-MM-DD".
func (r *ClickRepository) DailyCounts(ctx context.Context, linkID int64, since time.Time) (map[string]int64, error) {
	rows, err := r.db.Query(ctx, `
		SELECT to_char(clicked_at AT TIME ZONE 'UTC', 'YYYY-MM-DD'), COUNT(*)
		FROM clicks
		WHERE link_id = $1 AND clicked_at >= $2
		GROUP BY 1`, linkID, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[string]int64)
	for rows.Next() {
		var day string
		var n int64
		if err := rows.Scan(&day, &n); err != nil {
			return nil, err
		}
		counts[day] = n
	}
	return counts, rows.Err()
}

// TopBy returns the 10 most common values of a dimension (referrer, device, browser).
func (r *ClickRepository) TopBy(ctx context.Context, dim Dimension, linkID int64, since time.Time) ([]models.NameCount, error) {
	col, ok := dimensionColumns[dim]
	if !ok {
		return nil, fmt.Errorf("unknown dimension %q", dim)
	}
	rows, err := r.db.Query(ctx, `
		SELECT `+col+`, COUNT(*)
		FROM clicks
		WHERE link_id = $1 AND clicked_at >= $2
		GROUP BY 1
		ORDER BY 2 DESC, 1
		LIMIT 10`, linkID, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.NameCount, 0)
	for rows.Next() {
		var nc models.NameCount
		if err := rows.Scan(&nc.Name, &nc.Count); err != nil {
			return nil, err
		}
		items = append(items, nc)
	}
	return items, rows.Err()
}
