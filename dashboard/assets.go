package dashboard

import (
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
)

//go:embed dist
var distFS embed.FS

const entry = "src/main.ts"

type asset struct {
	body []byte
	typ  string
	gzip func() []byte
}

type bundle struct {
	script   string
	icon     string
	styles   []string
	preloads []string
	fonts    []string
}

type chunk struct {
	File    string   `json:"file"`
	CSS     []string `json:"css"`
	Imports []string `json:"imports"`
}

var types = map[string]string{
	".css":   "text/css; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".svg":   "image/svg+xml",
	".webp":  "image/webp",
	".woff2": "font/woff2",
}

var files, built = loadAssets()

func loadAssets() (map[string]asset, bundle) {
	byName := make(map[string]asset)
	var b bundle
	entries, _ := fs.ReadDir(distFS, "dist/assets")
	for _, e := range entries {
		name := e.Name()
		ext := path.Ext(name)
		body, _ := distFS.ReadFile("dist/assets/" + name)
		a := asset{body: body, typ: types[ext]}
		if ext != ".woff2" && ext != ".webp" {
			a.gzip = sync.OnceValue(func() []byte { return compress(body) })
		}
		byName[name] = a
		if ext == ".woff2" {
			b.fonts = append(b.fonts, name)
		}
	}
	raw, _ := distFS.ReadFile("dist/manifest.json")
	var m map[string]chunk
	if err := json.Unmarshal(raw, &m); err != nil {
		panic("dashboard: dist/manifest.json: " + err.Error())
	}
	b.icon = path.Base(m["src/assets/icon.svg"].File)
	b.script = path.Base(m[entry].File)
	seen := map[string]bool{entry: true}
	var walk func(chunk)
	walk = func(c chunk) {
		for _, css := range c.CSS {
			if css = path.Base(css); !slices.Contains(b.styles, css) {
				b.styles = append(b.styles, css)
			}
		}
		for _, i := range c.Imports {
			if !seen[i] {
				seen[i] = true
				b.preloads = append(b.preloads, path.Base(m[i].File))
				walk(m[i])
			}
		}
	}
	walk(m[entry])
	return byName, b
}

func compress(b []byte) []byte {
	var buf bytes.Buffer
	w, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	w.Write(b)
	w.Close()
	return buf.Bytes()
}

func serveAsset(w http.ResponseWriter, r *http.Request) {
	a, ok := files[r.PathValue("name")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	h.Set("Content-Type", a.typ)
	h.Set("Cache-Control", "public, max-age=31536000, immutable")
	body := a.body
	if a.gzip != nil {
		h.Set("Vary", "Accept-Encoding")
		if acceptsGzip(r.Header.Get("Accept-Encoding")) {
			h.Set("Content-Encoding", "gzip")
			body = a.gzip()
		}
	}
	h.Set("Content-Length", strconv.Itoa(len(body)))
	w.Write(body)
}

func acceptsGzip(header string) bool {
	for item := range strings.SplitSeq(header, ",") {
		name, params, _ := strings.Cut(item, ";")
		if !strings.EqualFold(strings.TrimSpace(name), "gzip") {
			continue
		}
		v, ok := strings.CutPrefix(strings.ReplaceAll(params, " ", ""), "q=")
		if !ok {
			return true
		}
		q, err := strconv.ParseFloat(v, 64)
		return err == nil && q > 0
	}
	return false
}
