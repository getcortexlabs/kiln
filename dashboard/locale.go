package dashboard

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

//go:embed locales
var localeFS embed.FS

const langCookie = "kiln_lang"

type locale struct {
	Tag  string
	text map[string]string
}

var (
	locales   = loadLocales()
	languages = listLanguages()
	english   = match("en")
)

func loadLocales() []*locale {
	entries, _ := fs.ReadDir(localeFS, "locales")
	out := make([]*locale, 0, len(entries))
	for _, e := range entries {
		b, _ := localeFS.ReadFile("locales/" + e.Name())
		lc := &locale{Tag: strings.TrimSuffix(e.Name(), ".json")}
		if err := json.Unmarshal(b, &lc.text); err != nil {
			panic("dashboard: locales/" + e.Name() + ": " + err.Error())
		}
		out = append(out, lc)
	}
	return out
}

func listLanguages() []language {
	out := make([]language, len(locales))
	for i, lc := range locales {
		out[i] = language{Tag: lc.Tag, Name: lc.text["lang.name"]}
	}
	return out
}

func match(tag string) *locale {
	for _, lc := range locales {
		if strings.EqualFold(lc.Tag, tag) {
			return lc
		}
	}
	base, _, _ := strings.Cut(tag, "-")
	for _, lc := range locales {
		if b, _, _ := strings.Cut(lc.Tag, "-"); strings.EqualFold(b, base) {
			return lc
		}
	}
	return nil
}

func negotiate(header string) *locale {
	var best *locale
	top := 0.0
	for item := range strings.SplitSeq(header, ",") {
		tag, params, _ := strings.Cut(item, ";")
		q := 1.0
		if v, ok := strings.CutPrefix(strings.TrimSpace(params), "q="); ok {
			var err error
			if q, err = strconv.ParseFloat(v, 64); err != nil {
				continue
			}
		}
		if q <= top {
			continue
		}
		if lc := match(strings.TrimSpace(tag)); lc != nil {
			best, top = lc, q
		}
	}
	return best
}

func (h *handler) locale(r *http.Request) *locale {
	if c, err := r.Cookie(langCookie); err == nil {
		if lc := match(c.Value); lc != nil {
			return lc
		}
	}
	if h.lang != nil {
		return h.lang
	}
	if lc := negotiate(r.Header.Get("Accept-Language")); lc != nil {
		return lc
	}
	return english
}

func (h *handler) pick(w http.ResponseWriter, r *http.Request, p string, q url.Values) {
	if lc := match(q.Get("lang")); lc != nil {
		http.SetCookie(w, &http.Cookie{
			Name:     langCookie,
			Value:    lc.Tag,
			Path:     h.cookiePath(),
			MaxAge:   365 * 24 * 60 * 60,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
	}
	q.Del("lang")
	target := h.prefix + p
	if len(q) > 0 {
		target += "?" + q.Encode()
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func (h *handler) cookiePath() string {
	if h.prefix == "" {
		return "/"
	}
	return h.prefix
}
