package dashboard

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/rafaelaugustos/kiln/driver"
)

type lineView struct {
	Seq     int64     `json:"seq"`
	Attempt int       `json:"attempt"`
	At      time.Time `json:"at"`
	Text    string    `json:"text"`
}

type logsView struct {
	State    driver.State `json:"state"`
	Progress int          `json:"progress"`
	Lines    []lineView   `json:"lines"`
}

func (h *handler) logs(w http.ResponseWriter, r *http.Request) {
	c, ok := h.store.(driver.Console)
	id, err := optID(r.PathValue("id"))
	if !ok || err != nil || id == 0 {
		fail(w, fmt.Errorf("%w: console of job %q", driver.ErrNotFound, r.PathValue("id")))
		return
	}
	q := r.URL.Query()
	var after int64
	if s := q.Get("after"); s != "" {
		if after, err = strconv.ParseInt(s, 10, 64); err != nil || after < 0 {
			fail(w, fmt.Errorf("%w: after %q", driver.ErrInvalid, s))
			return
		}
	}
	limit, err := limitParam(q.Get("limit"))
	if err != nil {
		fail(w, err)
		return
	}
	rec, err := h.c.Get(r.Context(), id)
	if err != nil {
		fail(w, err)
		return
	}
	ls, err := c.Logs(r.Context(), id, after, limit)
	if err != nil {
		fail(w, err)
		return
	}
	v := &logsView{State: rec.State, Progress: rec.Progress, Lines: make([]lineView, len(ls))}
	for i, l := range ls {
		v.Lines[i] = lineView(l)
	}
	writeJSON(w, http.StatusOK, v)
}
