package testimonial

import (
	"maps"
	"slices"
	"strings"
)

// Translations replaces spatie/laravel-translatable: a locale → text map stored in a JSON
// column exactly like the PHP package ({"en":"..","pt_BR":".."}). Model fields hold it as
// db.JSON[Translations] (the value is .V).
type Translations map[string]string

// Get returns the text of exactly locale, "" when missing.
func (t Translations) Get(locale string) string { return t[locale] }

// Set sets the text of locale.
func (t *Translations) Set(locale, text string) *Translations {
	if *t == nil {
		*t = Translations{}
	}
	(*t)[locale] = text
	return t
}

// Locales returns the locales with a value, sorted.
func (t Translations) Locales() []string { return slices.Sorted(maps.Keys(t)) }

// TranslateWith returns the text of locale, falling back to fallback, then to any non-empty
// text in locale order (like the PHP provider's fallback(fallbackAny: true)). "" when empty.
func (t Translations) TranslateWith(locale, fallback string) string {
	if text := t[locale]; text != "" {
		return text
	}
	if text := t[fallback]; text != "" {
		return text
	}
	for _, l := range t.Locales() {
		if t[l] != "" {
			return t[l]
		}
	}
	return ""
}

// Locales are the locales of the translatable columns.
type Locales struct {
	// Available is APP_AVAILABLE_LOCALES (comma list), else [APP_LOCALE] (default en).
	Available []string
	// Fallback is APP_FALLBACK_LOCALE, default en: tried when the requested locale has no text.
	Fallback string
}

// ParseLocales builds Locales from the APP_AVAILABLE_LOCALES, APP_LOCALE and
// APP_FALLBACK_LOCALE values ("" = unset).
func ParseLocales(available, locale, fallback string) Locales {
	l := Locales{Fallback: fallback}
	for part := range strings.SplitSeq(available, ",") {
		if part = strings.TrimSpace(part); part != "" {
			l.Available = append(l.Available, part)
		}
	}
	if len(l.Available) == 0 {
		l.Available = []string{locale}
	}
	if l.Available[0] == "" {
		l.Available[0] = "en"
	}
	if l.Fallback == "" {
		l.Fallback = "en"
	}
	return l
}
