package dashboard

import (
	"net/http"
	"time"
)

type limitView struct {
	Key       string    `json:"key"`
	Max       int       `json:"max"`
	Rate      int       `json:"rate"`
	PerMS     int64     `json:"per_ms"`
	Burst     int       `json:"burst"`
	Active    int       `json:"active"`
	Throttled int       `json:"throttled"`
	Reserved  int       `json:"reserved"`
	NextStart time.Time `json:"next_start,omitzero"`
}

type limitList struct {
	Limits []limitView `json:"limits"`
	Next   string      `json:"next,omitempty"`
}

func (h *handler) limits(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, err := limitParam(q.Get("limit"))
	if err != nil {
		fail(w, err)
		return
	}
	ls, err := h.lr.Limits(r.Context(), q.Get("after"), limit+1)
	if err != nil {
		fail(w, err)
		return
	}
	l := &limitList{}
	if len(ls) > limit {
		ls = ls[:limit]
		l.Next = ls[limit-1].Key
	}
	l.Limits = make([]limitView, len(ls))
	for i, li := range ls {
		l.Limits[i] = limitView{
			Key:       li.Key,
			Max:       li.Max,
			Rate:      li.Rate,
			PerMS:     li.Per.Milliseconds(),
			Burst:     li.Burst,
			Active:    li.Active,
			Throttled: li.Throttled,
			Reserved:  li.Reserved,
			NextStart: li.NextStart,
		}
	}
	writeJSON(w, http.StatusOK, l)
}
