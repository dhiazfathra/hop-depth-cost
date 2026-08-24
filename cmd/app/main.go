// Command app is every arm of the experiment behind a MODE switch, so all arms
// share one binary, one JSON encoder, one SQL statement and one pool
// configuration, and the only thing that varies between arms is the shape of
// the call graph in front of the identical composed read.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	_ "net/http/pprof" // exposed on PPROF_ADDR only
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/dhiazfathra/hop-depth-cost/internal/pb"
	"github.com/dhiazfathra/hop-depth-cost/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// req is every knob the load generator can turn, parsed identically by the
// gateway modes and the service node.
type req struct {
	user   int64
	limit  int
	offset int
	hops   int // remaining chain depth: > 1 forwards, == 1 reads the DB
	width  int // fanout branches
	tport  string
}

func params(r *http.Request) req {
	q := r.URL.Query()
	// An explicit 0 is a real value, not an absent one: the narrowest branch of
	// a wide fanout over a small payload legitimately gets limit=0 rows.
	num := func(k string, def int) int {
		if !q.Has(k) {
			return def
		}
		v, err := strconv.Atoi(q.Get(k))
		if err != nil {
			return def
		}
		return v
	}
	user, _ := strconv.ParseInt(q.Get("user"), 10, 64)
	if user == 0 {
		user = 1
	}
	tport := q.Get("t")
	if tport == "" {
		tport = "http"
	}
	return req{user: user, limit: num("limit", 4), offset: num("offset", 0),
		hops: num("hops", envInt("DEPTH", 1)), width: num("width", envInt("WIDTH", 1)),
		tport: tport}
}

func envInt(k string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil && v != 0 {
		return v
	}
	return def
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode: %v", err)
	}
}

func fail(w http.ResponseWriter, err error) {
	log.Printf("error: %v", err)
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("%s not set", k)
	}
	return v
}

func toPB(c *store.Composed) *pb.Composed {
	out := &pb.Composed{UserId: c.UserID, Name: c.Name, Email: c.Email, Bio: c.Bio,
		Orders: make([]*pb.Order, 0, len(c.Orders))}
	for i := range c.Orders {
		o := &c.Orders[i]
		out.Orders = append(out.Orders, &pb.Order{Id: o.ID, Sku: o.SKU, Qty: o.Qty,
			PriceCents: o.PriceCents, Note: o.Note})
	}
	return out
}

func fromPB(c *pb.Composed) *store.Composed {
	out := &store.Composed{UserID: c.GetUserId(), Name: c.GetName(), Email: c.GetEmail(),
		Bio: c.GetBio(), Orders: make([]store.Order, 0, len(c.GetOrders()))}
	for _, o := range c.GetOrders() {
		out.Orders = append(out.Orders, store.Order{ID: o.GetId(), SKU: o.GetSku(),
			Qty: o.GetQty(), PriceCents: o.GetPriceCents(), Note: o.GetNote()})
	}
	return out
}

// ---------------------------------------------------------------------------
// hop: one downstream node, reachable over either transport. The same type is
// the gateway's branch and the chain node's NEXT_HOP.

type hop struct {
	httpBase string
	httpCl   *http.Client
	grpcCl   pb.ReaderClient
}

func newHop(httpBase, grpcAddr string) *hop {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.MaxIdleConnsPerHost = 256
	t.MaxConnsPerHost = 256
	h := &hop{httpBase: httpBase, httpCl: &http.Client{Transport: t, Timeout: 30 * time.Second}}
	if grpcAddr != "" {
		conn, err := grpc.NewClient(grpcAddr,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
			grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(64<<20)))
		if err != nil {
			log.Fatal(err)
		}
		h.grpcCl = pb.NewReaderClient(conn)
	}
	return h
}

// hops splits the comma-separated TARGETS / TARGETS_GRPC pair into branches.
func hops(httpList, grpcList string) []*hop {
	hs := strings.Split(httpList, ",")
	gs := strings.Split(grpcList, ",")
	out := make([]*hop, 0, len(hs))
	for i, h := range hs {
		g := ""
		if i < len(gs) {
			g = gs[i]
		}
		out = append(out, newHop(strings.TrimSpace(h), strings.TrimSpace(g)))
	}
	return out
}

func (h *hop) getJSON(ctx context.Context, url string, v any) error {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := h.httpCl.Do(r)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return errors.New("upstream status " + resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

func (h *hop) read(ctx context.Context, q req) (*store.Composed, error) {
	if q.tport == "grpc" {
		res, err := h.grpcCl.Read(ctx, &pb.ReadRequest{UserId: q.user,
			Limit: int32(q.limit), Offset: int32(q.offset), Hops: int32(q.hops)})
		if err != nil {
			return nil, err
		}
		return fromPB(res), nil
	}
	var c store.Composed
	url := h.httpBase + "/read?user=" + strconv.FormatInt(q.user, 10) +
		"&limit=" + strconv.Itoa(q.limit) + "&offset=" + strconv.Itoa(q.offset) +
		"&hops=" + strconv.Itoa(q.hops)
	if err := h.getJSON(ctx, url, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

func (h *hop) ping(ctx context.Context, q req) error {
	if q.tport == "grpc" {
		_, err := h.grpcCl.Ping(ctx, &pb.PingRequest{Hops: int32(q.hops)})
		return err
	}
	var v struct{}
	return h.getJSON(ctx, h.httpBase+"/ping?hops="+strconv.Itoa(q.hops), &v)
}

// ---------------------------------------------------------------------------
// service node: reads its slice, or forwards the same slice one hop further.

type node struct {
	pb.UnimplementedReaderServer
	pool *pgxpool.Pool
	next *hop
}

func (n *node) serve(ctx context.Context, q req) (*store.Composed, error) {
	if q.hops > 1 && n.next != nil {
		q.hops--
		return n.next.read(ctx, q)
	}
	return store.Read(ctx, n.pool, q.user, q.limit, q.offset)
}

func (n *node) pingOn(ctx context.Context, q req) error {
	if q.hops > 1 && n.next != nil {
		q.hops--
		return n.next.ping(ctx, q)
	}
	return nil
}

func (n *node) Read(ctx context.Context, r *pb.ReadRequest) (*pb.Composed, error) {
	q := req{user: r.GetUserId(), limit: int(r.GetLimit()), offset: int(r.GetOffset()),
		hops: int(r.GetHops()), tport: "grpc"}
	c, err := n.serve(ctx, q)
	if err != nil {
		return nil, err
	}
	return toPB(c), nil
}

func (n *node) Ping(ctx context.Context, r *pb.PingRequest) (*pb.Empty, error) {
	return &pb.Empty{}, n.pingOn(ctx, req{hops: int(r.GetHops()), tport: "grpc"})
}

// ---------------------------------------------------------------------------
// gateway: width-W concurrent branches, each carrying hops of serial depth.
// width 1 is the pure serial chain; hops 1 is the pure fanout; hops 2 with
// width 3 is the BFF.

type gateway struct {
	branches []*hop
	// defHops is the mode's serial depth per branch when the request does not
	// override it: 1 for gw-fanout, 2 for gw-bff, DEPTH for gw-serial.
	defHops int
	fixed   int // fixed width, 0 = take it from the request
}

func (g *gateway) plan(q req) (int, int) {
	w := q.width
	if g.fixed > 0 {
		w = g.fixed
	}
	if w < 1 || w > len(g.branches) {
		w = len(g.branches)
	}
	h := q.hops
	if h < 1 {
		h = g.defHops
	}
	return w, h
}

func (g *gateway) composed(ctx context.Context, q req) (*store.Composed, error) {
	w, h := g.plan(q)
	parts := make([]*store.Composed, w)
	eg, ctx := errgroup.WithContext(ctx)
	for k := 0; k < w; k++ {
		k := k
		off, n := store.Slice(q.limit, w, k)
		eg.Go(func() error {
			c, err := g.branches[k].read(ctx, req{user: q.user, limit: n, offset: off,
				hops: h, tport: q.tport})
			parts[k] = c
			return err
		})
	}
	if err := eg.Wait(); err != nil {
		return nil, err
	}
	return store.Merge(parts), nil
}

func (g *gateway) floor(ctx context.Context, q req) error {
	w, h := g.plan(q)
	eg, ctx := errgroup.WithContext(ctx)
	for k := 0; k < w; k++ {
		k := k
		eg.Go(func() error { return g.branches[k].ping(ctx, req{hops: h, tport: q.tport}) })
	}
	return eg.Wait()
}

// ---------------------------------------------------------------------------

func serve(mux *http.ServeMux) {
	if addr := os.Getenv("PPROF_ADDR"); addr != "" {
		go func() { log.Println(http.ListenAndServe(addr, nil)) }() //nolint:gosec // debug only
	}
	addr := os.Getenv("LISTEN")
	if addr == "" {
		addr = ":8080"
	}
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("listening on %s", addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func main() {
	ctx := context.Background()
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})

	switch mode := mustEnv("MODE"); mode {
	case "monolith", "svc":
		pool, err := store.Pool(ctx)
		if err != nil {
			log.Fatal(err)
		}
		defer pool.Close()
		n := &node{pool: pool}
		if base := os.Getenv("NEXT_HOP"); base != "" {
			n.next = newHop(base, os.Getenv("NEXT_HOP_GRPC"))
		}
		read := func(w http.ResponseWriter, r *http.Request) {
			c, err := n.serve(r.Context(), params(r))
			if err != nil {
				fail(w, err)
				return
			}
			writeJSON(w, c)
		}
		mux.HandleFunc("/composed", read)
		mux.HandleFunc("/read", read)
		mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
			if err := n.pingOn(r.Context(), params(r)); err != nil {
				fail(w, err)
				return
			}
			writeJSON(w, struct{}{})
		})
		mux.HandleFunc("/floor", func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, struct{}{})
		})
		if mode == "svc" {
			lis, err := net.Listen("tcp", mustEnv("GRPC_LISTEN"))
			if err != nil {
				log.Fatal(err)
			}
			g := grpc.NewServer(grpc.MaxSendMsgSize(64<<20), grpc.MaxRecvMsgSize(64<<20))
			pb.RegisterReaderServer(g, n)
			go func() { log.Fatal(g.Serve(lis)) }()
		}

	case "gw-serial", "gw-fanout", "gw-bff":
		g := &gateway{branches: hops(mustEnv("TARGETS"), os.Getenv("TARGETS_GRPC"))}
		switch mode {
		case "gw-serial":
			g.defHops, g.fixed = envInt("DEPTH", 1), 1
		case "gw-fanout":
			g.defHops = 1
		case "gw-bff":
			g.defHops, g.fixed = envInt("DEPTH", 2), envInt("WIDTH", 3)
		}
		mux.HandleFunc("/composed", func(w http.ResponseWriter, r *http.Request) {
			c, err := g.composed(r.Context(), params(r))
			if err != nil {
				fail(w, err)
				return
			}
			writeJSON(w, c)
		})
		mux.HandleFunc("/floor", func(w http.ResponseWriter, r *http.Request) {
			if err := g.floor(r.Context(), params(r)); err != nil {
				fail(w, err)
				return
			}
			writeJSON(w, struct{}{})
		})

	default:
		log.Fatalf("unknown MODE %q", mode)
	}

	serve(mux)
}
