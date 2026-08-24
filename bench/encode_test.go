// Package bench measures where the added latency of one hop goes:
// serialization at each payload size, and the loopback transport floor.
package bench

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net"
	"testing"

	"github.com/dhiazfathra/hop-depth-cost/internal/pb"
	"github.com/dhiazfathra/hop-depth-cost/internal/store"
	"google.golang.org/protobuf/proto"
)

var sizes = []struct {
	name   string
	orders int
}{{"small", 4}, {"medium", 200}, {"large", 4000}}

func fixture(n int) *store.Composed {
	r := rand.New(rand.NewSource(20260824)) //nolint:gosec // deterministic fixture
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 "
	text := func(n int) string {
		b := make([]byte, n)
		for i := range b {
			b[i] = alphabet[r.Intn(len(alphabet))]
		}
		return string(b)
	}
	c := &store.Composed{UserID: 1, Name: "user-001", Email: "user001@example.test",
		Bio: text(120), Orders: make([]store.Order, 0, n)}
	for i := 0; i < n; i++ {
		c.Orders = append(c.Orders, store.Order{ID: int64(i + 1),
			SKU: fmt.Sprintf("SKU-%08d", r.Intn(1e8)), Qty: int32(r.Intn(9) + 1),
			PriceCents: int64(r.Intn(500000)), Note: text(200)})
	}
	return c
}

func toPB(c *store.Composed) *pb.Composed {
	out := &pb.Composed{UserId: c.UserID, Name: c.Name, Email: c.Email, Bio: c.Bio}
	for i := range c.Orders {
		o := &c.Orders[i]
		out.Orders = append(out.Orders, &pb.Order{Id: o.ID, Sku: o.SKU, Qty: o.Qty,
			PriceCents: o.PriceCents, Note: o.Note})
	}
	return out
}

func BenchmarkPayloadBytes(b *testing.B) {
	for _, s := range sizes {
		c := fixture(s.orders)
		j, err := json.Marshal(c)
		if err != nil {
			b.Fatal(err)
		}
		p, err := proto.Marshal(toPB(c))
		if err != nil {
			b.Fatal(err)
		}
		b.Logf("%s orders=%d json=%d bytes proto=%d bytes", s.name, s.orders, len(j), len(p))
	}
}

func BenchmarkJSONEncode(b *testing.B) {
	for _, s := range sizes {
		c := fixture(s.orders)
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if err := json.NewEncoder(io.Discard).Encode(c); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkJSONDecode(b *testing.B) {
	for _, s := range sizes {
		buf, err := json.Marshal(fixture(s.orders))
		if err != nil {
			b.Fatal(err)
		}
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				var c store.Composed
				if err := json.NewDecoder(bytes.NewReader(buf)).Decode(&c); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkProtoMarshal(b *testing.B) {
	for _, s := range sizes {
		m := toPB(fixture(s.orders))
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := proto.Marshal(m); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkProtoUnmarshal(b *testing.B) {
	for _, s := range sizes {
		buf, err := proto.Marshal(toPB(fixture(s.orders)))
		if err != nil {
			b.Fatal(err)
		}
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				var m pb.Composed
				if err := proto.Unmarshal(buf, &m); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkLoopbackRTT is the transport floor: one 1-byte request and response
// over an established localhost TCP connection, no HTTP, no serialization.
func BenchmarkLoopbackRTT(b *testing.B) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		buf := make([]byte, 1)
		for {
			if _, err := io.ReadFull(c, buf); err != nil {
				return
			}
			if _, err := c.Write(buf); err != nil {
				return
			}
		}
	}()
	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	_ = conn.(*net.TCPConn).SetNoDelay(true)
	buf := make([]byte, 1)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := conn.Write(buf); err != nil {
			b.Fatal(err)
		}
		if _, err := io.ReadFull(conn, buf); err != nil {
			b.Fatal(err)
		}
	}
}
