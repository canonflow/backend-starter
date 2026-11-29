package lang

import (
	"embed"
	_ "embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
)

//go:embed */*.json
var langFS embed.FS

// Used to holds placeholder values, e.g. Replace{"name": "Bob"} for ":name"
type Replace map[string]any

// Bundle holds every loaded language, flattened to dot-notation keys.
type Bundle struct {
	fallback string
	data     map[string]map[string]string // Locale -> "error.500" -> text
}

// Translator is bound to one locale. Create one per request.
type Translator struct {
	bundle *Bundle
	locale string
}

// New loads lang/<locale>/<group>.json once at startup
func New(fallback string) (*Bundle, error) {
	locales, err := fs.ReadDir(langFS, ".")
	if err != nil {
		return nil, err
	}

	b := &Bundle{fallback: fallback, data: map[string]map[string]string{}}

	for _, l := range locales {
		if !l.IsDir() {
			continue
		}
		locale := l.Name()
		flat := map[string]string{}

		files, err := fs.ReadDir(langFS, locale)
		if err != nil {
			return nil, err
		}

		for _, f := range files {
			if f.IsDir() || !strings.HasSuffix(f.Name(), ".json") {
				continue
			}
			group := strings.TrimSuffix(f.Name(), ".json") // "auth", "validation"

			raw, err := langFS.ReadFile(path.Join(locale, f.Name()))
			if err != nil {
				return nil, err
			}

			var tree map[string]any
			if err := json.Unmarshal(raw, &tree); err != nil {
				return nil, fmt.Errorf("parse %s/%s: %w", locale, f.Name(), err)
			}

			flatten(group, tree, flat) // group becomes the key prefix
		}

		b.data[locale] = flat
	}

	if _, ok := b.data[fallback]; !ok {
		return nil, fmt.Errorf("Fallback locale %q not found", fallback)
	}
	return b, nil
}

func flatten(prefix string, in map[string]any, out map[string]string) {
	for k, v := range in {
		key := prefix + "." + k
		switch val := v.(type) {
		case map[string]any:
			flatten(key, val, out)
		case string:
			out[key] = val
		default:
			out[key] = fmt.Sprint(val)
		}
	}
}

// Locale returns a translator for the given locale (falls back if unknown).
func (b *Bundle) Locale(locale string) *Translator {
	if _, ok := b.data[locale]; !ok {
		locale = b.fallback
	}

	return &Translator{
		bundle: b,
		locale: locale,
	}
}

// Get is the equivalent of Laravel's __() / trans().
func (t *Translator) Get(key string, replace ...Replace) string {
	text := key // default when there is no translator or no translation

	if t != nil && t.bundle != nil {
		var ok bool
		text, ok = t.bundle.data[t.locale][key]

		if !ok {
			text, ok = t.bundle.data[t.bundle.fallback][key]
		}

		if !ok {
			text = key
		}
	}

	if len(replace) > 0 {
		text = applyReplace(text, replace[0])
	}

	return text
}

// Choice is a simple trans_choice(): "One item|:count items".
func (t *Translator) Choice(key string, count int, replace ...Replace) string {
	parts := strings.Split(t.Get(key), "|")

	idx := 0
	if count != 1 && len(parts) > 1 {
		idx = 1
	}

	r := Replace{"count": count}
	if len(replace) > 0 {
		for k, v := range replace[0] {
			r[k] = v
		}
	}

	return applyReplace(strings.TrimSpace(parts[idx]), r)
}

func (t *Translator) CurrentLocale() string {
	if t.locale == "" {
		return t.bundle.fallback
	}
	return t.locale
}

func applyReplace(text string, r Replace) string {
	keys := make([]string, 0, len(r))
	for k := range r {
		keys = append(keys, k)
	}

	sort.Slice(keys, func(i, j int) bool {
		return len(keys[i]) > len(keys[j])
	})

	var pairs []string
	for _, k := range keys {
		v := fmt.Sprint(r[k])

		pairs = append(pairs,
			":"+strings.ToUpper(k), strings.ToUpper(v),
			":"+ucfirst(k), ucfirst(v),
			":"+k, v,
		)
	}

	return strings.NewReplacer(pairs...).Replace(text)
}

func ucfirst(s string) string {
	if s == "" {
		return s
	}

	return strings.ToUpper(s[:1]) + s[1:]
}
