package dashboard

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"strings"

	"github.com/rafaelaugustos/kiln/driver"
)

//go:embed templates
var templateFS embed.FS

var shell = template.Must(template.ParseFS(templateFS, "templates/shell.html"))

const themeCookie = "kiln_theme"

type language struct {
	Tag  string `json:"tag"`
	Name string `json:"name"`
}

type boot struct {
	Prefix  string            `json:"prefix"`
	Title   string            `json:"title"`
	Lang    string            `json:"lang"`
	Langs   []language        `json:"langs"`
	Text    map[string]string `json:"text"`
	Write   bool              `json:"write"`
	Actor   string            `json:"actor,omitempty"`
	Limits  bool              `json:"limits"`
	Console bool              `json:"console"`
}

type page struct {
	Boot     boot
	Theme    string
	NoScript string
	Script   string
	Icon     string
	Styles   []string
	Preloads []string
	Fonts    []string
}

func (h *handler) page(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, http.StatusOK)
}

func (h *handler) jobPage(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if id, err := optID(key); (err != nil || id == 0) && !driver.State(key).Valid() {
		h.render(w, r, http.StatusNotFound)
		return
	}
	h.render(w, r, http.StatusOK)
}

func (h *handler) batchPage(w http.ResponseWriter, r *http.Request) {
	if id, err := optID(r.PathValue("id")); err != nil || id == 0 {
		h.render(w, r, http.StatusNotFound)
		return
	}
	h.render(w, r, http.StatusOK)
}

func (h *handler) render(w http.ResponseWriter, r *http.Request, code int) {
	lc := h.locale(r)
	_, console := h.store.(driver.Console)
	p := &page{
		Boot: boot{
			Prefix:  h.prefix,
			Title:   h.opt.Title,
			Lang:    lc.Tag,
			Langs:   languages,
			Text:    lc.text,
			Write:   writable(r),
			Limits:  h.lr != nil,
			Console: console,
		},
		Theme:    theme(r),
		NoScript: lc.text["noscript"],
		Script:   h.asset(built.script),
		Icon:     h.asset(built.icon),
		Styles:   h.assets(built.styles),
		Preloads: h.assets(built.preloads),
		Fonts:    h.assets(built.fonts),
	}
	if h.opt.Actor != nil {
		p.Boot.Actor = h.opt.Actor(r)
	}
	var b bytes.Buffer
	if err := shell.Execute(&b, p); err != nil {
		http.Error(w, "kiln: render: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	w.Write(b.Bytes())
}

func (h *handler) asset(name string) string {
	return h.prefix + "/assets/" + name
}

func (h *handler) assets(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = h.asset(n)
	}
	return out
}

func theme(r *http.Request) string {
	if c, err := r.Cookie(themeCookie); err == nil && (c.Value == "light" || c.Value == "dark") {
		return c.Value
	}
	return ""
}

func fail(w http.ResponseWriter, err error) {
	code := http.StatusInternalServerError
	switch {
	case errors.Is(err, driver.ErrNotFound):
		code = http.StatusNotFound
	case errors.Is(err, driver.ErrInvalid), errors.Is(err, driver.ErrTooLarge):
		code = http.StatusBadRequest
	case errors.Is(err, driver.ErrConflict):
		code = http.StatusConflict
	case errors.Is(err, context.Canceled):
		return
	}
	writeJSON(w, code, map[string]string{"error": err.Error()})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func decode(r *http.Request, v any) error {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("%w: body: %v", driver.ErrInvalid, err)
	}
	return nil
}

func isAPI(p string) bool {
	return p == "/api" || strings.HasPrefix(p, "/api/")
}
