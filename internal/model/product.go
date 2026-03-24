package model

import "time"

// Product представляет продукт в системе.
type Product struct {
	ID          int64      `db:"id"`
	Code        string     `db:"code"`
	Name        string     `db:"name"`
	Rate        float64    `db:"rate"`
	LastSyncAt  *time.Time `db:"last_sync_at"`
	IsModerated bool       `db:"is_moderated"`
}
