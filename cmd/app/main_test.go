package main

import (
	"net/http/httptest"
	"testing"

	"github.com/dhiazfathra/hop-depth-cost/internal/pb"
	"github.com/dhiazfathra/hop-depth-cost/internal/store"
)

func TestParamsDefaults(t *testing.T) {
	q := params(httptest.NewRequest("GET", "/composed", nil))
	if q.user != 1 || q.limit != 4 || q.hops != 1 || q.width != 1 || q.tport != "http" {
		t.Fatalf("bad defaults: %+v", q)
	}
	q = params(httptest.NewRequest("GET", "/composed?user=7&limit=4000&hops=5&width=3&t=grpc", nil))
	if q.user != 7 || q.limit != 4000 || q.hops != 5 || q.width != 3 || q.tport != "grpc" {
		t.Fatalf("bad parse: %+v", q)
	}
}

// An explicit limit=0 is the empty branch of a wide fanout over a small
// payload. Defaulting it back to 4 silently made fanout5/small return more rows
// than the monolith, so it is pinned here.
func TestParamsExplicitZeroIsNotAbsent(t *testing.T) {
	q := params(httptest.NewRequest("GET", "/read?user=1&limit=0&offset=0&hops=1", nil))
	if q.limit != 0 {
		t.Fatalf("limit = %d, want 0", q.limit)
	}
}

func TestFromPBRoundTrip(t *testing.T) {
	in := &pb.Composed{UserId: 3, Name: "n", Email: "e", Bio: "b",
		Orders: []*pb.Order{{Id: 1, Sku: "s", Qty: 2, PriceCents: 5, Note: "x"}}}
	got := fromPB(toPB(fromPB(in)))
	if got.UserID != 3 || len(got.Orders) != 1 || got.Orders[0].SKU != "s" ||
		got.Orders[0].Qty != 2 || got.Orders[0].PriceCents != 5 {
		t.Fatalf("bad mapping: %+v", got)
	}
}

func TestGatewayPlan(t *testing.T) {
	g := &gateway{branches: make([]*hop, 5), defHops: 1, fixed: 1}
	if w, h := g.plan(req{width: 5, hops: 3}); w != 1 || h != 3 {
		t.Fatalf("serial gateway: w=%d h=%d want 1,3", w, h)
	}
	g = &gateway{branches: make([]*hop, 5), defHops: 1}
	if w, h := g.plan(req{width: 3, hops: 1}); w != 3 || h != 1 {
		t.Fatalf("fanout gateway: w=%d h=%d want 3,1", w, h)
	}
	if w, _ := g.plan(req{width: 99, hops: 1}); w != 5 {
		t.Fatalf("width clamp: %d want 5", w)
	}
}

// Slices must tile the row set exactly, so total DB rows read is constant
// across every width for every payload.
func TestSliceTilesExactly(t *testing.T) {
	for _, limit := range []int{4, 200, 4000} {
		for _, w := range []int{1, 3, 5} {
			total, want := 0, 0
			for k := 0; k < w; k++ {
				off, n := store.Slice(limit, w, k)
				if off != want {
					t.Fatalf("limit=%d w=%d k=%d offset=%d want %d", limit, w, k, off, want)
				}
				want += n
				total += n
			}
			if total != limit {
				t.Fatalf("limit=%d w=%d rows=%d", limit, w, total)
			}
		}
	}
}

func TestMergeTakesHeaderFromFirstNonEmptyBranch(t *testing.T) {
	got := store.Merge([]*store.Composed{
		{Orders: []store.Order{}},
		{UserID: 1, Name: "u", Orders: []store.Order{{ID: 1}}},
		{UserID: 1, Name: "u", Orders: []store.Order{{ID: 2}}},
	})
	if got.UserID != 1 || got.Name != "u" || len(got.Orders) != 2 ||
		got.Orders[0].ID != 1 || got.Orders[1].ID != 2 {
		t.Fatalf("bad merge: %+v", got)
	}
}
