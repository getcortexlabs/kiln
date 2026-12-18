// Command demo serves the dashboard over an in-memory store that a pottery shop keeps busy, with a
// day of history behind it. It is what the dashboard is developed and photographed against.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/rafaelaugustos/kiln"
	"github.com/rafaelaugustos/kiln/dashboard"
	"github.com/rafaelaugustos/kiln/driver"
	"github.com/rafaelaugustos/kiln/memstore"
)

type confirm struct {
	Order    int     `json:"order"`
	Customer string  `json:"customer"`
	Total    float64 `json:"total"`
}

type receipt struct {
	To    string `json:"to"`
	Order int    `json:"order"`
}

type photo struct {
	Key   string `json:"key"`
	Sizes []int  `json:"sizes"`
}

type invoice struct {
	Order  int    `json:"order"`
	Format string `json:"format"`
}

type stock struct {
	SKU       string `json:"sku"`
	Warehouse string `json:"warehouse"`
}

type webhook struct {
	URL   string `json:"url"`
	Event string `json:"event"`
}

type catalog struct {
	Supplier string `json:"supplier"`
	Rows     int    `json:"rows"`
}

type report struct {
	Day string `json:"day"`
}

func (confirm) Kind() string { return "order.confirm" }
func (receipt) Kind() string { return "email.receipt" }
func (photo) Kind() string   { return "photo.resize" }
func (invoice) Kind() string { return "invoice.render" }
func (stock) Kind() string   { return "stock.sync" }
func (webhook) Kind() string { return "webhook.deliver" }
func (catalog) Kind() string { return "catalog.import" }
func (report) Kind() string  { return "report.daily" }

func (r report) Title() string  { return "Daily report, " + r.Day }
func (c catalog) Title() string { return "Import catalog from " + c.Supplier }

type clock struct {
	mu   sync.Mutex
	at   time.Time
	live bool
}

func (c *clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.live {
		return time.Now()
	}
	return c.at
}

func (c *clock) set(t time.Time) {
	c.mu.Lock()
	c.at = t
	c.mu.Unlock()
}

func (c *clock) start() {
	c.mu.Lock()
	c.live = true
	c.mu.Unlock()
}

var (
	names     = []string{"ana", "bruno", "carla", "diego", "elena", "fabio", "gina", "hugo"}
	suppliers = []string{"Terra Clay", "North Glaze Co.", "Porcelana Real"}
	failures  = []string{
		"smtp: 451 4.7.1 greylisted, try again later",
		"dial tcp 10.0.4.12:443: i/o timeout",
		"webhook: unexpected status 502 Bad Gateway",
		"payments: idempotency key already used",
	}
	order int
	mu    sync.Mutex
)

func sample() (kiln.Args, []kiln.InsertOption) {
	mu.Lock()
	order++
	n := 48000 + order
	mu.Unlock()
	who := names[rand.IntN(len(names))]
	switch r := rand.IntN(100); {
	case r < 26:
		return receipt{To: who + "@example.com", Order: n}, []kiln.InsertOption{kiln.Queue("mail")}
	case r < 46:
		return confirm{Order: n, Customer: who, Total: math.Round(rand.Float64()*24000) / 100}, []kiln.InsertOption{kiln.Queue("critical"), kiln.Priority(10)}
	case r < 66:
		return photo{Key: fmt.Sprintf("pots/%d.jpg", n), Sizes: []int{320, 960, 1920}}, []kiln.InsertOption{kiln.Queue("media"), kiln.Tags{"images"}}
	case r < 78:
		return invoice{Order: n, Format: "pdf"}, []kiln.InsertOption{kiln.Queue("media"), kiln.Tags{"billing"}}
	case r < 88:
		return stock{SKU: fmt.Sprintf("VASE-%03d", n%400), Warehouse: "lisbon"},
			[]kiln.InsertOption{kiln.Limit{Key: "erp", Max: 3}}
	}
	return webhook{URL: "https://partner.example/hooks", Event: "order.paid"},
		[]kiln.InsertOption{kiln.Tags{"partner"}, kiln.Limit{Key: "partner.example", Rate: 90, Per: time.Minute, Burst: 8}}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func backfill(ctx context.Context, c *kiln.Client, s *memstore.Store, t *clock) {
	const server = "history"
	queues := []string{"critical", "mail", "media", "default"}
	end := time.Now()
	for at := end.Add(-24 * time.Hour); at.Before(end); at = at.Add(time.Minute) {
		t.set(at)
		day := 0.5 + 0.5*math.Sin(float64(at.Hour()*60+at.Minute())/1440*2*math.Pi-math.Pi/2)
		n := int(6 + 22*day + rand.Float64()*8)
		for range n {
			a, opts := sample()
			_, err := c.Enqueue(ctx, a, append(opts, kiln.MaxAttempts(1))...)
			must(err)
		}
		for {
			jobs, err := s.Claim(ctx, driver.ClaimQuery{Queues: queues, Limit: 100, Server: server})
			must(err)
			if len(jobs) == 0 {
				break
			}
			outs := make([]driver.Outcome, len(jobs))
			for i, j := range jobs {
				outs[i] = driver.Outcome{Ref: j.Ref, State: driver.Succeeded}
				if rand.IntN(400) == 0 && at.Before(end.Add(-20*time.Minute)) {
					outs[i] = driver.Outcome{Ref: j.Ref, State: driver.Failed, Reason: "exhausted", Error: failures[rand.IntN(len(failures))],
						Trace: "goroutine 84 [running]:\nshop/mail.(*Sender).Send(0xc0001a2000, {0x1042f, 0x1c})\n\t/app/mail/send.go:61 +0x1f4\nshop/jobs.sendReceipt()\n\t/app/jobs/receipt.go:27 +0x88"}
				}
			}
			_, err = s.Finish(ctx, server, outs)
			must(err)
		}
	}
}

func work(base time.Duration, fail int) func(context.Context) error {
	return func(ctx context.Context) error {
		d := time.Duration((0.4 + rand.Float64()*1.4) * float64(base))
		select {
		case <-time.After(d):
		case <-ctx.Done():
			return ctx.Err()
		}
		if rand.IntN(1000) < fail {
			return errors.New(failures[rand.IntN(len(failures))])
		}
		return nil
	}
}

func handle[T kiln.Args](m *kiln.Mux, base time.Duration, fail int) {
	run := work(base, fail)
	kiln.Handle(m, func(ctx context.Context, j *kiln.Job[T]) error {
		if err := run(ctx); err != nil {
			return err
		}
		return j.SetOutput(map[string]any{"ok": true, "ms": base.Milliseconds()})
	}, kiln.Delays(20*time.Second, 90*time.Second))
}

func mux() *kiln.Mux {
	m := kiln.NewMux()
	handle[confirm](m, 900*time.Millisecond, 10)
	handle[receipt](m, 700*time.Millisecond, 30)
	handle[photo](m, 2200*time.Millisecond, 8)
	handle[invoice](m, 2600*time.Millisecond, 8)
	handle[stock](m, 3*time.Second, 20)
	handle[webhook](m, 600*time.Millisecond, 60)
	handle[report](m, 6*time.Second, 0)
	kiln.Handle(m, func(ctx context.Context, j *kiln.Job[catalog]) error {
		j.Logf("downloading price list from %s", j.Args.Supplier)
		steps := 40
		for i := range steps {
			select {
			case <-time.After(900 * time.Millisecond):
			case <-ctx.Done():
				return ctx.Err()
			}
			j.SetProgress((i + 1) * 100 / steps)
			if i%3 == 0 {
				j.Logf("rows %d-%d of %d imported", i*j.Args.Rows/steps, (i+1)*j.Args.Rows/steps, j.Args.Rows)
			}
		}
		j.Logf("done, %d rows", j.Args.Rows)
		return j.SetOutput(map[string]any{"rows": j.Args.Rows, "skipped": rand.IntN(12)})
	})
	return m
}

func serve(ctx context.Context, c *kiln.Client) {
	for i, name := range []string{"studio-a", "studio-b", "studio-c"} {
		s, err := kiln.NewServer(c, mux(), kiln.ServerConfig{
			Name: name,
			Pools: []kiln.Pool{
				{Queues: []string{"critical", "default", "mail"}, Workers: 6 + i*2},
				{Queues: []string{"media", "imports"}, Workers: 4 + i},
			},
		})
		must(err)
		go s.Run(ctx)
	}
}

func produce(ctx context.Context, c *kiln.Client, perSecond float64) {
	for ctx.Err() == nil {
		wave := 0.6 + 0.5*math.Sin(float64(time.Now().Unix())/40)
		time.Sleep(time.Duration(rand.ExpFloat64() / (perSecond * wave) * float64(time.Second)))
		a, opts := sample()
		id, err := c.Enqueue(ctx, a, append(opts, kiln.MaxAttempts(3))...)
		if err != nil {
			continue
		}
		switch r := rand.IntN(40); r {
		case 0:
			c.Enqueue(ctx, receipt{To: "ops@example.com", Order: int(id)}, kiln.After{id}, kiln.Queue("mail"))
		case 1:
			c.Enqueue(ctx, stock{SKU: "GLAZE-07", Warehouse: "porto"}, kiln.Delay(time.Duration(30+rand.IntN(600))*time.Second))
		}
	}
}

func extras(ctx context.Context, c *kiln.Client) {
	must(c.SyncRecurring(ctx, "reports",
		kiln.RecurringSpec{ID: "daily-report", Spec: "0 7 * * *", Args: report{Day: "yesterday"}},
		kiln.RecurringSpec{ID: "weekly-digest", Spec: "0 9 * * 1", Args: report{Day: "last week"}, Options: []kiln.RecurringOption{kiln.Queue("mail")}},
	))
	must(c.SyncRecurring(ctx, "stock",
		kiln.RecurringSpec{ID: "stock-sync", Spec: "* * * * *", Args: stock{SKU: "*", Warehouse: "lisbon"}},
		kiln.RecurringSpec{ID: "catalog-refresh", Spec: "*/5 * * * *", Args: catalog{Supplier: suppliers[0], Rows: 4200}, Options: []kiln.RecurringOption{kiln.Queue("imports")}},
	))
	must(c.PauseRecurring(ctx, "weekly-digest"))
	must(c.PauseQueue(ctx, "newsletter"))
	for ctx.Err() == nil {
		b := &kiln.Batch{Description: "Autumn collection", Meta: map[string]string{"season": "autumn", "owner": "ana"}}
		for i := range 60 {
			b.Add(photo{Key: fmt.Sprintf("autumn/%02d.jpg", i), Sizes: []int{960}}, kiln.Queue("media"))
		}
		nested := &kiln.Batch{Description: "Autumn invoices"}
		for i := range 12 {
			nested.Add(invoice{Order: 9000 + i, Format: "pdf"}, kiln.Queue("media"))
		}
		b.AddBatch(nested)
		b.Then(receipt{To: "ana@example.com", Order: 1}, kiln.Queue("mail"))
		c.StartBatch(ctx, b)
		for _, s := range suppliers {
			c.Enqueue(ctx, catalog{Supplier: s, Rows: 800 + rand.IntN(9000)}, kiln.Queue("imports"), kiln.Tags{"catalog"})
		}
		select {
		case <-time.After(3 * time.Minute):
		case <-ctx.Done():
		}
	}
}

func main() {
	addr := flag.String("addr", "localhost:8090", "address to listen on")
	prefix := flag.String("prefix", "/kiln", "path of the dashboard")
	mode := flag.String("mode", "busy", "busy, cold (no servers), idle (no jobs) or fresh (empty store)")
	rate := flag.Float64("rate", 7, "jobs enqueued per second in busy mode")
	actor := flag.String("actor", "Ana", "name of the signed-in user")
	readOnly := flag.Bool("readonly", false, "turn actions off")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	t := &clock{at: time.Now()}
	store := memstore.New(memstore.Clock(t.now))
	client := kiln.NewClient(store)
	if *mode != "fresh" {
		backfill(ctx, client, store, t)
	}
	t.start()
	switch *mode {
	case "busy":
		serve(ctx, client)
		go produce(ctx, client, *rate)
		go extras(ctx, client)
	case "idle":
		_, err := client.DeleteWhere(ctx, kiln.Filter{State: kiln.Failed})
		must(err)
		serve(ctx, client)
	case "cold":
		for range 14 {
			a, opts := sample()
			client.Enqueue(ctx, a, opts...)
		}
	}

	access := dashboard.ReadWrite
	if *readOnly {
		access = dashboard.ReadOnly
	}
	srv := &http.Server{Addr: *addr, Handler: dashboard.New(client, dashboard.Options{
		Prefix:    *prefix,
		Authorize: func(*http.Request) dashboard.Access { return access },
		Actor:     func(*http.Request) string { return *actor },
	})}
	go func() {
		<-ctx.Done()
		srv.Close()
	}()
	log.Printf("demo: http://%s%s/", *addr, *prefix)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
