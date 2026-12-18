package dashboard

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/rafaelaugustos/kiln/driver"
)

type batchView struct {
	ID             int64                  `json:"id"`
	Parent         int64                  `json:"parent,omitempty"`
	Description    string                 `json:"description,omitempty"`
	Meta           json.RawMessage        `json:"meta,omitempty"`
	Total          int64                  `json:"total"`
	Nested         int64                  `json:"nested,omitempty"`
	NestedFinished int64                  `json:"nested_finished,omitempty"`
	Sealed         bool                   `json:"sealed"`
	Finished       bool                   `json:"finished"`
	Counts         map[driver.State]int64 `json:"counts"`
	CreatedAt      time.Time              `json:"created_at,omitzero"`
	FinishedAt     time.Time              `json:"finished_at,omitzero"`
}

type batchPage struct {
	*batchView
	Children *batchList `json:"nested_batches,omitempty"`
}

type batchList struct {
	Batches []*batchView `json:"batches"`
	Next    string       `json:"next,omitempty"`
}

func (h *handler) viewBatch(b *driver.Batch) *batchView {
	v := &batchView{
		ID:             b.ID,
		Parent:         b.Parent,
		Description:    b.Description,
		Total:          b.Total,
		Nested:         b.Nested,
		NestedFinished: b.NestedFinished,
		Sealed:         b.Sealed,
		Finished:       !b.FinishedAt.IsZero(),
		Counts:         b.Counts,
		CreatedAt:      b.CreatedAt,
		FinishedAt:     b.FinishedAt,
	}
	if v.Counts == nil {
		v.Counts = map[driver.State]int64{}
	}
	if len(b.Meta) > 0 {
		m, _ := json.Marshal(b.Meta)
		v.Meta = h.redact("", PartMeta, m)
	}
	return v
}

func (h *handler) batches(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, err := limitParam(q.Get("limit"))
	if err != nil {
		fail(w, err)
		return
	}
	parent, err := optID(q.Get("parent"))
	if err != nil {
		fail(w, err)
		return
	}
	pg, err := h.store.Batches(r.Context(), driver.BatchQuery{Limit: limit, Cursor: q.Get("cursor"), Parent: parent})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.listBatches(pg))
}

func (h *handler) listBatches(pg driver.BatchPage) *batchList {
	l := &batchList{Batches: make([]*batchView, len(pg.Batches)), Next: pg.Next}
	for i := range pg.Batches {
		l.Batches[i] = h.viewBatch(&pg.Batches[i])
	}
	return l
}

func (h *handler) batch(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		fail(w, fmt.Errorf("%w: batch %q", driver.ErrNotFound, r.PathValue("id")))
		return
	}
	b, err := h.store.Batch(r.Context(), id)
	if err != nil {
		fail(w, err)
		return
	}
	p := &batchPage{batchView: h.viewBatch(&b)}
	if b.Nested > 0 {
		pg, err := h.store.Batches(r.Context(), driver.BatchQuery{Parent: id, Limit: 10})
		if err != nil {
			fail(w, err)
			return
		}
		p.Children = h.listBatches(pg)
	}
	writeJSON(w, http.StatusOK, p)
}
