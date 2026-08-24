// Package store owns the single SQL read used by every arm of the experiment.
package store

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Order is one order row of the composed read.
type Order struct {
	ID         int64  `json:"id"`
	SKU        string `json:"sku"`
	Qty        int32  `json:"qty"`
	PriceCents int64  `json:"price_cents"`
	Note       string `json:"note"`
}

// Composed is the client-facing shape. Every arm returns exactly this JSON.
type Composed struct {
	UserID int64   `json:"user_id"`
	Name   string  `json:"name"`
	Email  string  `json:"email"`
	Bio    string  `json:"bio"`
	Orders []Order `json:"orders"`
}

// Query is the one SQL statement used identically by every arm, so the DB work
// is held constant across call-graph shapes. The OFFSET lets a fanout branch
// read its own slice of the very same ordered row set: the W branches of a
// width-W fanout together read exactly the rows the monolith reads alone.
const Query = `SELECT u.id, u.name, u.email, u.bio,
       o.id, o.sku, o.qty, o.price_cents, o.note
FROM users u JOIN orders o ON o.user_id = u.id
WHERE u.id = $1 ORDER BY o.id LIMIT $2 OFFSET $3`

// Pool opens a pgx pool with pool settings fixed across arms.
func Pool(ctx context.Context) (*pgxpool.Pool, error) {
	dsn := os.Getenv("DATABASE_URL")
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	maxConns := 16
	if v := os.Getenv("POOL_MAX_CONNS"); v != "" {
		if n, e := strconv.Atoi(v); e == nil {
			maxConns = n
		}
	}
	cfg.MaxConns = int32(maxConns)
	cfg.MinConns = int32(maxConns)
	return pgxpool.NewWithConfig(ctx, cfg)
}

// Slice returns the [offset, offset+limit) row range of branch k of a width-w
// split of limit rows. The w slices of a limit tile it exactly, so total rows
// read is independent of shape even when limit is not divisible by w.
func Slice(limit, w, k int) (off, n int) {
	start := limit * k / w
	end := limit * (k + 1) / w
	return start, end - start
}

// Merge concatenates branch results in branch order, which reproduces the
// monolith's ORDER BY o.id exactly, so the client bytes are identical.
func Merge(parts []*Composed) *Composed {
	out := &Composed{Orders: make([]Order, 0)}
	for _, p := range parts {
		if p == nil {
			continue
		}
		if out.UserID == 0 {
			out.UserID, out.Name, out.Email, out.Bio = p.UserID, p.Name, p.Email, p.Bio
		}
		out.Orders = append(out.Orders, p.Orders...)
	}
	return out
}

// Read runs Query and folds the rows into a Composed value. An empty slice
// (offset past the end, which happens for a narrow payload split many ways) is
// not an error: it carries no user header and Merge takes the header from a
// sibling branch.
func Read(ctx context.Context, p *pgxpool.Pool, userID int64, limit, offset int) (*Composed, error) {
	rows, err := p.Query(ctx, Query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &Composed{Orders: make([]Order, 0, limit)}
	for rows.Next() {
		var o Order
		if err := rows.Scan(&out.UserID, &out.Name, &out.Email, &out.Bio,
			&o.ID, &o.SKU, &o.Qty, &o.PriceCents, &o.Note); err != nil {
			return nil, err
		}
		out.Orders = append(out.Orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if out.UserID == 0 && limit > 0 && offset == 0 {
		return nil, fmt.Errorf("user %d not found", userID)
	}
	return out, nil
}
