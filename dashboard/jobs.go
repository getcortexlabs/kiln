package dashboard

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/rafaelaugustos/kiln"
	"github.com/rafaelaugustos/kiln/driver"
)

const (
	pageSize  = 50
	maxIDs    = 1000
	retryScan = 2000
)

type jobList struct {
	State driver.State `json:"state"`
	Queue string       `json:"queue,omitempty"`
	Kind  string       `json:"kind,omitempty"`
	Batch int64        `json:"batch,omitempty"`
	Tag   string       `json:"tag,omitempty"`
	Jobs  []*jobView   `json:"jobs"`
	Next  string       `json:"next,omitempty"`
}

func (h *handler) jobsIndex(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, h.prefix+"/jobs/"+string(driver.Enqueued), http.StatusFound)
}

func (h *handler) jobs(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if id, err := strconv.ParseInt(key, 10, 64); err == nil {
		h.detail(w, r, id)
		return
	}
	st := driver.State(key)
	if !st.Valid() {
		fail(w, fmt.Errorf("%w: state %q", driver.ErrNotFound, key))
		return
	}
	q := r.URL.Query()
	l := &jobList{State: st, Queue: q.Get("queue"), Kind: q.Get("kind"), Tag: q.Get("tag")}
	var err error
	if l.Batch, err = optID(q.Get("batch")); err != nil {
		fail(w, err)
		return
	}
	limit, err := limitParam(q.Get("limit"))
	if err != nil {
		fail(w, err)
		return
	}
	pg, err := h.c.List(r.Context(), kiln.JobQuery{
		State: st, Queue: l.Queue, Kind: l.Kind, BatchID: l.Batch, Tag: l.Tag, Limit: limit, Cursor: q.Get("cursor"),
	})
	if err != nil {
		fail(w, err)
		return
	}
	l.Jobs, l.Next = h.viewAll(pg.Records), pg.Next
	writeJSON(w, http.StatusOK, l)
}

func (h *handler) retries(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, err := limitParam(q.Get("limit"))
	if err != nil {
		fail(w, err)
		return
	}
	l := &jobList{State: driver.Scheduled, Jobs: []*jobView{}}
	l.Next, err = h.scanRetries(r.Context(), q.Get("cursor"), limit, func(rec *driver.Record) {
		l.Jobs = append(l.Jobs, h.view(rec))
	})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, l)
}

func (h *handler) scanRetries(ctx context.Context, cursor string, limit int, add func(*driver.Record)) (string, error) {
	for scanned := 0; limit > 0 && scanned < retryScan; {
		pg, err := h.scheduled(ctx, cursor, 500)
		if err != nil {
			return "", err
		}
		for n := upTo(pg.Records, limit); n > 0 && n < len(pg.Records); n = upTo(pg.Records, limit) {
			if pg, err = h.scheduled(ctx, cursor, n); err != nil {
				return "", err
			}
		}
		for i := range pg.Records {
			if pg.Records[i].Attempt > 0 {
				add(&pg.Records[i])
				limit--
			}
		}
		if cursor = pg.Next; cursor == "" {
			return "", nil
		}
		scanned += len(pg.Records)
	}
	return cursor, nil
}

func (h *handler) scheduled(ctx context.Context, cursor string, limit int) (driver.Page, error) {
	return h.c.List(ctx, kiln.JobQuery{State: driver.Scheduled, Limit: limit, Cursor: cursor})
}

func upTo(recs []driver.Record, n int) int {
	for i := range recs {
		if recs[i].Attempt == 0 {
			continue
		}
		if n--; n == 0 {
			return i + 1
		}
	}
	return 0
}

func (h *handler) detail(w http.ResponseWriter, r *http.Request, id int64) {
	rec, err := h.c.Get(r.Context(), id)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.view(&rec))
}

type selection struct {
	IDs   []int64      `json:"ids"`
	State driver.State `json:"state"`
	Queue string       `json:"queue"`
	Kind  string       `json:"kind"`
	Batch int64        `json:"batch"`
}

func (h *handler) bulk(w http.ResponseWriter, r *http.Request) {
	var s selection
	if err := decode(r, &s); err != nil {
		fail(w, err)
		return
	}
	if len(s.IDs) > maxIDs {
		fail(w, fmt.Errorf("%w: more than %d ids", driver.ErrInvalid, maxIDs))
		return
	}
	n, err := h.apply(r.Context(), r.PathValue("op"), kiln.Filter{IDs: s.IDs, State: s.State, Queue: s.Queue, Kind: s.Kind, BatchID: s.Batch})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"count": n})
}

func (h *handler) jobAction(w http.ResponseWriter, r *http.Request) {
	id, err := optID(r.PathValue("id"))
	if err != nil || id == 0 {
		fail(w, fmt.Errorf("%w: job %q", driver.ErrNotFound, r.PathValue("id")))
		return
	}
	n, err := h.apply(r.Context(), r.PathValue("op"), kiln.Filter{IDs: []int64{id}})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"count": n})
}

func (h *handler) apply(ctx context.Context, op string, f kiln.Filter) (int, error) {
	switch op {
	case "requeue":
		return h.c.RequeueWhere(ctx, f)
	case "delete":
		return h.c.DeleteWhere(ctx, f)
	}
	return 0, fmt.Errorf("%w: action %q", driver.ErrNotFound, op)
}

func optID(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%w: id %q", driver.ErrInvalid, s)
	}
	return n, nil
}

func limitParam(s string) (int, error) {
	if s == "" {
		return pageSize, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 500 {
		return 0, fmt.Errorf("%w: limit %q", driver.ErrInvalid, s)
	}
	return n, nil
}
