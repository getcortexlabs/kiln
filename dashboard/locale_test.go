package dashboard

import (
	"encoding/json"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rafaelaugustos/kiln"
	"github.com/rafaelaugustos/kiln/driver"
	"github.com/rafaelaugustos/kiln/memstore"
)

func catalogs(t *testing.T) map[string]map[string]string {
	t.Helper()
	out := make(map[string]map[string]string)
	entries, err := fs.ReadDir(localeFS, "locales")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		b, err := localeFS.ReadFile("locales/" + e.Name())
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]string
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		out[strings.TrimSuffix(e.Name(), ".json")] = m
	}
	return out
}

func placeholders(s string) []string {
	var out []string
	for _, p := range regexp.MustCompile(`\{(\w+)\}`).FindAllStringSubmatch(s, -1) {
		out = append(out, p[1])
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func TestCatalogs(t *testing.T) {
	t.Parallel()
	all := catalogs(t)
	en := all["en"]
	if en == nil || all["pt-BR"] == nil {
		t.Fatalf("catalogs %v", slices.Sorted(maps.Keys(all)))
	}
	for k, v := range en {
		if v == "" {
			t.Errorf("en: %s is empty", k)
		}
		if base, ok := strings.CutSuffix(k, ".one"); ok && en[base+".other"] == "" {
			t.Errorf("en: %s has no .other", k)
		}
		if base, ok := strings.CutSuffix(k, ".other"); ok && en[base+".one"] == "" {
			t.Errorf("en: %s has no .one", k)
		}
	}
	for tag, c := range all {
		for k, v := range en {
			got, ok := c[k]
			if !ok {
				t.Errorf("%s: missing %s", tag, k)
				continue
			}
			if got == "" {
				t.Errorf("%s: %s is empty", tag, k)
			}
			if a, b := placeholders(v), placeholders(got); !slices.Equal(a, b) {
				t.Errorf("%s: %s has placeholders %v, en has %v", tag, k, b, a)
			}
		}
		for k := range c {
			if _, ok := en[k]; !ok {
				t.Errorf("%s: %s is not in en", tag, k)
			}
		}
		if lc := match(tag); lc == nil || lc.Tag != tag || lc.text["lang.name"] != c["lang.name"] {
			t.Errorf("%s: not loaded", tag)
		}
	}
}

func TestCatalogKeysUsed(t *testing.T) {
	t.Parallel()
	en := catalogs(t)["en"]
	spaces := make(map[string]bool)
	for k := range en {
		ns, _, _ := strings.Cut(k, ".")
		spaces[ns] = true
	}
	has := func(where, key string) {
		t.Helper()
		if _, ok := en[key]; ok {
			return
		}
		if _, ok := en[key+".one"]; ok {
			if _, ok := en[key+".other"]; ok {
				return
			}
		}
		t.Errorf("%s uses %s, which is not in the catalogs", where, key)
	}

	goKey := regexp.MustCompile(`"([a-z]+(?:\.[a-z0-9_]+)+)"`)
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range goKey.FindAllStringSubmatch(string(b), -1) {
			if ns, _, _ := strings.Cut(m[1], "."); spaces[ns] {
				has(name, m[1])
			}
		}
	}
	for _, s := range driver.States {
		has("label", "state."+string(s))
		has("label", "state."+string(s)+".jobs")
		has("label", "state."+string(s)+".job")
	}
	for _, code := range []int{http.StatusBadRequest, http.StatusNotFound, http.StatusConflict, http.StatusInternalServerError} {
		has("LoadState.vue", "status."+strconv.Itoa(code))
	}
	literal := regexp.MustCompile(`(?:^|[^.a-zA-Z0-9_])(t|plural|split)\('([^']+)'\s*[,)]`)
	err = filepath.WalkDir("ui/src", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ext := filepath.Ext(path); ext != ".ts" && ext != ".vue" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range literal.FindAllStringSubmatch(string(data), -1) {
			if m[1] == "plural" {
				has(path, m[2]+".one")
				has(path, m[2]+".other")
			} else {
				has(path, m[2])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestNegotiate(t *testing.T) {
	t.Parallel()
	for header, want := range map[string]string{
		"":                                       "",
		"pt-BR":                                  "pt-BR",
		"pt":                                     "pt-BR",
		"pt-PT":                                  "pt-BR",
		"PT-br":                                  "pt-BR",
		"en-US,en;q=0.9":                         "en",
		"fr, pt;q=0.5":                           "pt-BR",
		"pt;q=0.4, en;q=0.8":                     "en",
		"en;q=0.8, pt-BR":                        "pt-BR",
		"fr-CA, fr;q=0.9, pt-BR;q=0.8, en;q=0.7": "pt-BR",
		"de, *;q=0.5":                            "",
		"pt-BR;q=0":                              "",
		"pt;q=abc, en;q=0.1":                     "en",
	} {
		got := ""
		if lc := negotiate(header); lc != nil {
			got = lc.Tag
		}
		if got != want {
			t.Errorf("negotiate(%q) = %q, want %q", header, got, want)
		}
	}
}

func TestLanguage(t *testing.T) {
	t.Parallel()
	c := kiln.NewClient(memstore.New())
	tests := []struct {
		option, cookie, accept string
		want                   string
	}{
		{"", "", "", "en"},
		{"", "", "pt-BR,pt;q=0.9,en;q=0.8", "pt-BR"},
		{"", "", "pt-PT", "pt-BR"},
		{"", "", "fr, en;q=0.5", "en"},
		{"", "", "fr", "en"},
		{"pt-BR", "", "en", "pt-BR"},
		{"pt-BR", "", "", "pt-BR"},
		{"pt-BR", "en", "pt-BR", "en"},
		{"", "pt-BR", "en", "pt-BR"},
		{"", "pt", "", "pt-BR"},
		{"", "xx", "pt", "pt-BR"},
		{"xx", "", "pt", "pt-BR"},
		{"xx", "", "", "en"},
		{"en", "xx", "pt-BR", "en"},
	}
	for _, tt := range tests {
		h := New(c, Options{Authorize: grant(ReadOnly), Language: tt.option})
		r := httptest.NewRequest(http.MethodGet, "/queues", nil)
		if tt.cookie != "" {
			r.AddCookie(&http.Cookie{Name: "kiln_lang", Value: tt.cookie})
		}
		if tt.accept != "" {
			r.Header.Set("Accept-Language", tt.accept)
		}
		if got := h.(*handler).locale(r).Tag; got != tt.want {
			t.Errorf("option %q, cookie %q, Accept-Language %q: %s, want %s", tt.option, tt.cookie, tt.accept, got, tt.want)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if want := `<html lang="` + tt.want + `">`; !strings.Contains(w.Body.String(), want) {
			t.Errorf("option %q, cookie %q, Accept-Language %q: page lacks %s", tt.option, tt.cookie, tt.accept, want)
		}
	}
}

func TestLanguagePicker(t *testing.T) {
	t.Parallel()
	f := seed(t)
	for _, prefix := range []string{"", "/kiln"} {
		h := New(f.c, Options{Authorize: grant(ReadOnly), Prefix: prefix})
		res := get(h, prefix+"/jobs/failed?queue=work&lang=pt-BR")
		if res.code != http.StatusSeeOther || res.hdr.Get("Location") != prefix+"/jobs/failed?queue=work" {
			t.Fatalf("%q: %d %q", prefix, res.code, res.hdr.Get("Location"))
		}
		path := prefix
		if path == "" {
			path = "/"
		}
		want := "kiln_lang=pt-BR; Path=" + path + "; Max-Age=31536000; HttpOnly; SameSite=Lax"
		if got := res.hdr.Get("Set-Cookie"); got != want {
			t.Errorf("%q: cookie %q, want %q", prefix, got, want)
		}

		page := do(h, http.MethodGet, res.hdr.Get("Location"), nil, "Cookie", "kiln_lang=pt-BR")
		b := readBoot(t, page)
		if b.Lang != "pt-BR" || b.Text["nav.overview"] != "Visão geral" || !slices.Contains(b.Langs, language{Tag: "en", Name: "English"}) {
			t.Errorf("wrong language options: %s %+v", b.Lang, b.Langs)
		}

		res = get(h, prefix+"/?lang=pt")
		if res.code != http.StatusSeeOther || res.hdr.Get("Location") != prefix+"/" || !strings.HasPrefix(res.hdr.Get("Set-Cookie"), "kiln_lang=pt-BR;") {
			t.Errorf("%q: base tag: %d %q %q", prefix, res.code, res.hdr.Get("Location"), res.hdr.Get("Set-Cookie"))
		}
		res = get(h, prefix+"/queues?lang=xx")
		if res.code != http.StatusSeeOther || res.hdr.Get("Location") != prefix+"/queues" || res.hdr.Get("Set-Cookie") != "" {
			t.Errorf("%q: unknown tag: %d %q %q", prefix, res.code, res.hdr.Get("Location"), res.hdr.Get("Set-Cookie"))
		}
		res = get(h, prefix+"/api/jobs/failed?lang=pt-BR")
		if res.code != http.StatusOK || res.hdr.Get("Set-Cookie") != "" || !strings.HasPrefix(res.hdr.Get("Content-Type"), "application/json") {
			t.Errorf("%q: api: %d %q", prefix, res.code, res.hdr.Get("Set-Cookie"))
		}
	}
}

func TestPortuguesePages(t *testing.T) {
	t.Parallel()
	f := seed(t)
	h := New(f.c, Options{Authorize: grant(ReadWrite), Language: "pt-BR", Actor: func(*http.Request) string { return "ana" }})
	for _, path := range []string{"/", "/jobs/failed", "/queues", "/recurring", "/servers", "/batches", "/limits", "/retries"} {
		page := get(h, path)
		b := readBoot(t, page)
		if page.code != http.StatusOK || b.Lang != "pt-BR" || !maps.Equal(b.Text, match("pt-BR").text) || !strings.Contains(page.body, "<noscript>"+b.Text["noscript"]+"</noscript>") {
			t.Errorf("%s: missing Portuguese dashboard data", path)
		}
	}
}
