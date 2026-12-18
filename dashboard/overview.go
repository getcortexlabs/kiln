package dashboard

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"time"

	"github.com/rafaelaugustos/kiln/driver"
)

type counts struct {
	Awaiting   int64 `json:"awaiting"`
	Scheduled  int64 `json:"scheduled"`
	Throttled  int64 `json:"throttled"`
	Enqueued   int64 `json:"enqueued"`
	Processing int64 `json:"processing"`
	Failed     int64 `json:"failed"`
	Retries    int64 `json:"retries"`
	Succeeded  int64 `json:"succeeded"`
	Deleted    int64 `json:"deleted"`
	Capped     bool  `json:"capped"`
}

type snapshot struct {
	Counts    counts `json:"counts"`
	Servers   int    `json:"servers"`
	Workers   int    `json:"workers"`
	Running   int    `json:"running"`
	Queues    int    `json:"queues"`
	Paused    int    `json:"paused_queues"`
	Recurring int    `json:"recurring"`

	queues  []driver.QueueInfo
	servers []driver.ServerInfo
	kinds   []string
}

func (h *handler) loadOverview(ctx context.Context) (*snapshot, error) {
	c, err := h.store.Counts(ctx)
	if err != nil {
		return nil, err
	}
	servers, err := h.store.Servers(ctx)
	if err != nil {
		return nil, err
	}
	queues, err := h.store.Queues(ctx)
	if err != nil {
		return nil, err
	}
	recs, err := h.store.Recurrings(ctx)
	if err != nil {
		return nil, err
	}
	s := &snapshot{
		Counts:    counts(c),
		Servers:   len(servers),
		Queues:    len(queues),
		Recurring: len(recs),
		queues:    queues,
		servers:   servers,
	}
	kinds := make(map[string]struct{})
	for _, sv := range servers {
		s.Workers += sv.Workers
		s.Running += sv.Running
		for _, k := range sv.Kinds {
			kinds[k] = struct{}{}
		}
	}
	for _, r := range recs {
		kinds[r.Template.Kind] = struct{}{}
	}
	for _, q := range queues {
		if q.Paused {
			s.Paused++
		}
	}
	s.kinds = slices.AppendSeq(make([]string, 0, len(kinds)), maps.Keys(kinds))
	slices.Sort(s.kinds)
	return s, nil
}

type overviewDetail struct {
	*snapshot
	Kinds      []string     `json:"kinds"`
	QueueList  []queueView  `json:"queue_list"`
	ServerList []serverView `json:"server_list"`
}

func (h *handler) overview(w http.ResponseWriter, r *http.Request) {
	s, err := h.stats.get(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	if r.URL.Query().Get("detail") != "1" {
		writeJSON(w, http.StatusOK, s)
		return
	}
	writeJSON(w, http.StatusOK, &overviewDetail{
		snapshot:   s,
		Kinds:      s.kinds,
		QueueList:  queueViews(s.queues),
		ServerList: serverViews(s.servers),
	})
}

type chart struct {
	Step   int64   `json:"step"`
	Points []point `json:"points"`
}

type point struct {
	At        time.Time `json:"at"`
	Succeeded int64     `json:"succeeded"`
	Failed    int64     `json:"failed"`
	Deleted   int64     `json:"deleted"`
	Retried   int64     `json:"retried"`
}

func (h *handler) loadSeries(ctx context.Context, window, step time.Duration) (*chart, error) {
	now, err := h.store.Now(ctx)
	if err != nil {
		return nil, err
	}
	n := int(window / step)
	from := now.Truncate(step).Add(-time.Duration(n-1) * step)
	pts, err := h.store.Series(ctx, from, now, step)
	if err != nil {
		return nil, err
	}
	c := &chart{Step: int64(step / time.Second), Points: make([]point, n)}
	for i := range c.Points {
		c.Points[i].At = from.Add(time.Duration(i) * step).UTC()
	}
	for _, p := range pts {
		i := int(p.At.Sub(from) / step)
		if i < 0 || i >= n {
			continue
		}
		q := &c.Points[i]
		q.Succeeded += p.Succeeded
		q.Failed += p.Failed
		q.Deleted += p.Deleted
		q.Retried += p.Retried
	}
	return c, nil
}

func (h *handler) series(w http.ResponseWriter, r *http.Request) {
	m := h.hour
	switch v := r.URL.Query().Get("range"); v {
	case "", "1h":
	case "24h":
		m = h.day
	default:
		fail(w, fmt.Errorf("%w: range %q", driver.ErrInvalid, v))
		return
	}
	c, err := m.get(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}
