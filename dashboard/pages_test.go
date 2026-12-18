package dashboard

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/rafaelaugustos/kiln"
	"github.com/rafaelaugustos/kiln/driver"
	"github.com/rafaelaugustos/kiln/memstore"
)

func readBoot(t *testing.T, r response) boot {
	t.Helper()
	_, tail, ok := strings.Cut(r.body, `<script type="application/json" id="boot">`)
	data, _, end := strings.Cut(tail, "</script>")
	if !ok || !end {
		t.Fatal("missing boot data")
	}
	var b boot
	if err := json.Unmarshal([]byte(data), &b); err != nil {
		t.Fatal(err)
	}
	return b
}

func TestPages(t *testing.T) {
	t.Parallel()
	f := seed(t)
	for _, access := range []Access{ReadOnly, ReadWrite} {
		h := New(f.c, Options{Authorize: grant(access), Title: "Acme jobs", Actor: func(*http.Request) string { return "ana" }})
		paths := []string{"/", "/jobs/" + strconv.FormatInt(f.failed, 10), "/retries", "/recurring", "/limits", "/queues", "/servers", "/batches", "/batches/" + strconv.FormatInt(f.batch, 10)}
		for _, state := range driver.States {
			paths = append(paths, "/jobs/"+string(state))
		}
		for _, path := range paths {
			r := get(h, path)
			if r.code != http.StatusOK || r.hdr.Get("Content-Type") != "text/html; charset=utf-8" {
				t.Fatalf("%s: %d %s", path, r.code, r.hdr.Get("Content-Type"))
			}
			b := readBoot(t, r)
			if b.Title != "Acme jobs" || b.Actor != "ana" || b.Write != (access == ReadWrite) || !b.Limits || !b.Console {
				t.Errorf("%s: incorrect settings", path)
			}
			for _, want := range []string{`<div id="app"></div>`, `<script type="module" src="/assets/` + built.script + `">`, `href="/assets/` + built.icon + `"`, `href="/assets/` + built.styles[0] + `"`} {
				if !strings.Contains(r.body, want) {
					t.Errorf("%s missing %s", path, want)
				}
			}
			for _, forbidden := range []string{"<script>", " style=", " onclick", "hunter2"} {
				if strings.Contains(r.body, forbidden) {
					t.Errorf("%s: unexpected %q", path, forbidden)
				}
			}
		}
	}
}

func TestNotFound(t *testing.T) {
	t.Parallel()
	f := seed(t)
	h := New(f.c, Options{Authorize: grant(ReadOnly)})
	for _, path := range []string{"/nope", "/jobs/bogus", "/api/jobs/999999", "/api/batches/999", "/batches/x", "/jobs/../queues", "//jobs/failed"} {
		if res := get(h, path); res.code != http.StatusNotFound {
			t.Errorf("%s: status %d", path, res.code)
		}
	}
	res := get(h, "/api/jobs/999999")
	if res.code != http.StatusNotFound || !strings.Contains(res.body, `"error"`) {
		t.Errorf("api: %d %s", res.code, res.body)
	}
	if res := get(h, "/api/jobs/failed?batch=x"); res.code != http.StatusBadRequest {
		t.Errorf("bad batch: %d", res.code)
	}
	if res := get(h, "/api/jobs/failed?cursor=bogus"); res.code != http.StatusBadRequest {
		t.Errorf("bad cursor: %d", res.code)
	}
}

func TestEscaping(t *testing.T) {
	t.Parallel()
	f := seed(t)
	id := f.enqueue(email{To: `<script>alert(1)</script>`, Secret: `"><img src=x onerror=alert(1)>`})
	actor := "</script><script>alert(1)</script>"
	h := New(f.c, Options{Authorize: grant(ReadOnly), Actor: func(*http.Request) string { return actor }})
	if readBoot(t, get(h, "/")).Actor != actor {
		t.Fatal("actor lost in transit")
	}
	for _, path := range []string{"/jobs/enqueued", "/jobs/" + strconv.FormatInt(id, 10)} {
		res := get(h, path)
		if res.code != http.StatusOK {
			t.Fatalf("%s: %d", path, res.code)
		}
		if strings.Contains(res.body, "<script>alert") || strings.Contains(res.body, "<img src=x") {
			t.Errorf("%s: unescaped args", path)
		}
	}
}

type report struct {
	Day string `json:"day"`
}

func (report) Kind() string { return "report.build" }

func (r report) Title() string { return "Report for " + r.Day }

func TestTitlesAndTags(t *testing.T) {
	t.Parallel()
	s := memstore.New()
	f := &fixture{t: t, store: s, c: kiln.NewClient(s)}
	id := func(n int64) string { return strconv.FormatInt(n, 10) }
	first := f.enqueue(report{Day: "monday"}, kiln.Tags{"reports", "a&b"})
	monday := id(first)
	weekly := id(f.enqueue(report{Day: "sunday"}, kiln.Title("Weekly digest"), kiln.Tags{"reports"}))
	plain := id(f.enqueue(resize{Key: "plain.png"}))
	h := New(f.c, Options{Authorize: grant(ReadWrite)})

	for _, tt := range []struct{ path, want string }{
		{"/api/jobs/enqueued?tag=a%26b", `"id":` + monday},
		{"/api/jobs/scheduled?tag=reports", `"jobs":[]`},
		{"/api/jobs/" + weekly, `"title":"Weekly digest"`},
		{"/api/jobs/" + plain, `"kind":"image.resize"`},
	} {
		res := get(h, tt.path)
		if res.code != http.StatusOK || !strings.Contains(res.body, tt.want) {
			t.Errorf("%s missing %s", tt.path, tt.want)
		}
	}

	page := decodeJSON[struct {
		Tag  string `json:"tag"`
		Jobs []struct {
			Title string `json:"title"`
		} `json:"jobs"`
	}](t, h, "/api/jobs/enqueued?tag=reports")
	if page.Tag != "reports" || len(page.Jobs) != 2 || page.Jobs[0].Title != "Report for monday" || page.Jobs[1].Title != "Weekly digest" {
		t.Errorf("api page %+v", page)
	}

	if res := postJSON(h, "/api/jobs/delete", `{"state":"enqueued","tag":"reports"}`); res.code != http.StatusBadRequest {
		t.Errorf("delete all matching a tag: status %d", res.code)
	}
	if st := f.state(first); st != kiln.Enqueued {
		t.Errorf("job %d is %s after a refused delete", first, st)
	}
}

func TestPrefix(t *testing.T) {
	t.Parallel()
	f := seed(t)
	strip := http.NewServeMux()
	strip.Handle("/kiln/", http.StripPrefix("/kiln", New(f.c, Options{Prefix: "/kiln", Authorize: grant(ReadWrite)})))
	direct := http.NewServeMux()
	direct.Handle("/kiln/", New(f.c, Options{Prefix: "/kiln/", Authorize: grant(ReadWrite)}))
	failed := strconv.FormatInt(f.failed, 10)
	for name, h := range map[string]http.Handler{"strip": strip, "direct": direct} {
		t.Run(name, func(t *testing.T) {
			res := get(h, "/kiln/")
			if res.code != http.StatusOK {
				t.Fatalf("status %d", res.code)
			}
			for _, w := range []string{`"prefix":"/kiln"`, `href="/kiln/assets/`, `src="/kiln/assets/` + built.script} {
				if !strings.Contains(res.body, w) {
					t.Errorf("missing %q", w)
				}
			}
			if res := get(h, "/kiln/jobs/"+failed); res.code != http.StatusOK || readBoot(t, res).Prefix != "/kiln" {
				t.Errorf("detail: %d", res.code)
			}
			if res := get(h, "/kiln/api/overview"); res.code != http.StatusOK {
				t.Errorf("api: %d", res.code)
			}
			if res := get(h, "/kiln/jobs"); res.hdr.Get("Location") != "/kiln/jobs/enqueued" {
				t.Errorf("index redirect %q", res.hdr.Get("Location"))
			}
			for _, op := range []string{"pause", "resume"} {
				if res := postJSON(h, "/kiln/api/queues/mailers/"+op, ""); res.code != http.StatusNoContent {
					t.Errorf("%s: %d", op, res.code)
				}
			}
		})
	}
	root := New(f.c, Options{Authorize: grant(ReadWrite)})
	if res := get(root, "/"); !strings.Contains(res.body, `src="/assets/`+built.script) || readBoot(t, res).Prefix != "" {
		t.Error("root mount links")
	}
}

func TestNewPanicsWithoutAuthorize(t *testing.T) {
	t.Parallel()
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	New(kiln.NewClient(memstore.New()), Options{})
}

func TestNestedBatchPages(t *testing.T) {
	t.Parallel()
	c := kiln.NewClient(memstore.New())
	outer := &kiln.Batch{Description: "Monthly close"}
	inner := &kiln.Batch{Description: "Account 7"}
	inner.Add(resize{Key: "a7.png"})
	outer.AddBatch(inner)
	id, err := c.StartBatch(t.Context(), outer)
	if err != nil {
		t.Fatal(err)
	}
	h := New(c, Options{Authorize: grant(ReadOnly)})
	sid := strconv.FormatInt(id, 10)

	r := get(h, "/api/batches/"+sid)
	for _, want := range []string{`"nested_batches"`, "Account 7", `"nested":1`} {
		if r.code != http.StatusOK || !strings.Contains(r.body, want) {
			t.Errorf("outer page: %d, missing %q", r.code, want)
		}
	}
	children := decodeJSON[struct {
		Batches []struct {
			ID     int64 `json:"id"`
			Parent int64 `json:"parent"`
		} `json:"batches"`
	}](t, h, "/api/batches?parent="+sid)
	if len(children.Batches) != 1 || children.Batches[0].Parent != id {
		t.Fatalf("children %+v", children)
	}
	r = get(h, "/api/batches/"+strconv.FormatInt(children.Batches[0].ID, 10))
	if r.code != http.StatusOK || !strings.Contains(r.body, `"parent":`+sid) {
		t.Errorf("inner page: %d, no link to the parent", r.code)
	}
	r = do(h, http.MethodGet, "/batches/"+sid, nil, "Accept-Language", "pt-BR")
	if readBoot(t, r).Text["batch.nested_done"] != match("pt-BR").text["batch.nested_done"] {
		t.Errorf("pt-BR outer page has no nested summary")
	}
}
