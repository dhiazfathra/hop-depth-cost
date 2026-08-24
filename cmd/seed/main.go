// Command seed builds the fixed-seed dataset. Same data on every run.
package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"

	"github.com/dhiazfathra/hop-depth-cost/internal/store"
	"github.com/jackc/pgx/v5"
)

const (
	users         = 50
	ordersPerUser = 4000
	noteLen       = 200
	seed          = 20260824
)

const schema = `
DROP TABLE IF EXISTS orders;
DROP TABLE IF EXISTS users;
CREATE TABLE users (
  id bigint PRIMARY KEY, name text NOT NULL, email text NOT NULL, bio text NOT NULL);
CREATE TABLE orders (
  id bigint PRIMARY KEY, user_id bigint NOT NULL REFERENCES users(id),
  sku text NOT NULL, qty int NOT NULL, price_cents bigint NOT NULL, note text NOT NULL);
CREATE INDEX orders_user_id_idx ON orders (user_id, id);
`

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 "

func text(r *rand.Rand, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = alphabet[r.Intn(len(alphabet))]
	}
	return string(b)
}

func main() {
	ctx := context.Background()
	pool, err := store.Pool(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, schema); err != nil {
		log.Fatal(err)
	}

	r := rand.New(rand.NewSource(seed)) //nolint:gosec // deterministic fixture, not crypto
	urows := make([][]any, 0, users)
	orows := make([][]any, 0, users*ordersPerUser)
	var oid int64
	for u := int64(1); u <= users; u++ {
		urows = append(urows, []any{u, fmt.Sprintf("user-%03d", u),
			fmt.Sprintf("user%03d@example.test", u), text(r, 120)})
		for i := 0; i < ordersPerUser; i++ {
			oid++
			orows = append(orows, []any{oid, u, fmt.Sprintf("SKU-%08d", r.Intn(1e8)),
				int32(r.Intn(9) + 1), int64(r.Intn(500000)), text(r, noteLen)})
		}
	}
	if _, err := pool.CopyFrom(ctx, pgx.Identifier{"users"},
		[]string{"id", "name", "email", "bio"}, pgx.CopyFromRows(urows)); err != nil {
		log.Fatal(err)
	}
	if _, err := pool.CopyFrom(ctx, pgx.Identifier{"orders"},
		[]string{"id", "user_id", "sku", "qty", "price_cents", "note"},
		pgx.CopyFromRows(orows)); err != nil {
		log.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "ANALYZE users; ANALYZE orders;"); err != nil {
		log.Fatal(err)
	}
	log.Printf("seeded %d users x %d orders", users, ordersPerUser)
}
