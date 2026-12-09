package testimonial_test

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	tm "github.com/jeffersongoncalves/laravel-go-testimonial"
)

func newApp(t *testing.T, env map[string]string) *laraveltest.Client {
	t.Helper()
	vars := map[string]string{"DATABASE_URL": "sqlite::memory:"}
	maps.Copy(vars, env)
	return laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{tm.New()},
	}, laraveltest.Env(vars), laraveltest.RefreshDatabase)
}

func create(t *testing.T, client *laraveltest.Client, m tm.Testimonial) tm.Testimonial {
	t.Helper()
	if m.Name == "" {
		m.Name = "John Doe"
	}
	if err := model.Create(client.Context(), &m); err != nil {
		t.Fatal(err)
	}
	got, err := model.Find[tm.Testimonial](client.Context(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func content(c tm.Translations) db.JSON[tm.Translations] { return db.NewJSON(c) }

func TestStoresAndRetrievesTranslatedContentPerLocale(t *testing.T) {
	client := newApp(t, nil)
	ctx := client.Context()
	got := create(t, client, tm.Testimonial{Content: content(tm.Translations{"en": "Great service!", "pt_BR": "Ótimo serviço!"}), IsActive: true})
	if v := tm.Translate(ctx, got.Content.V, "en"); v != "Great service!" {
		t.Errorf("en = %q", v)
	}
	if v := tm.Translate(ctx, got.Content.V, "pt_BR"); v != "Ótimo serviço!" {
		t.Errorf("pt_BR = %q", v)
	}
}

func TestFallsBackToTheFallbackLocale(t *testing.T) {
	client := newApp(t, map[string]string{"APP_FALLBACK_LOCALE": "en"})
	got := create(t, client, tm.Testimonial{Content: content(tm.Translations{"en": "Great service!"})})
	if v := tm.Translate(client.Context(), got.Content.V, "pt_BR"); v != "Great service!" {
		t.Errorf("pt_BR = %q", v)
	}
	if v := got.Content.V.Get("pt_BR"); v != "" {
		t.Errorf("exact pt_BR = %q", v)
	}
}

func TestKeepsPlainColumns(t *testing.T) {
	client := newApp(t, nil)
	got := create(t, client, tm.Testimonial{
		Name: "John Doe", Role: new("CEO"), Company: new("Acme Inc."), Avatar: new("avatars/john.png"),
		Content: content(tm.Translations{"en": "Great service!"}), Rating: new(int64(5)), Order: 3, IsActive: true,
	})
	if got.Name != "John Doe" || *got.Role != "CEO" || *got.Company != "Acme Inc." || *got.Avatar != "avatars/john.png" {
		t.Errorf("got %+v", got)
	}
	if *got.Rating != 5 || got.Order != 3 || !got.IsActive || got.CreatedAt == nil {
		t.Errorf("rating %v, order %d, active %v, created %v", got.Rating, got.Order, got.IsActive, got.CreatedAt)
	}
}

func TestAllowsRoleCompanyAvatarAndRatingToBeNull(t *testing.T) {
	client := newApp(t, nil)
	got := create(t, client, tm.Testimonial{Content: content(tm.Translations{"en": "Nice"})})
	if got.Role != nil || got.Company != nil || got.Avatar != nil || got.Rating != nil {
		t.Errorf("got %+v", got)
	}
}

func TestScopesActiveTestimonials(t *testing.T) {
	client := newApp(t, nil)
	create(t, client, tm.Testimonial{Content: content(tm.Translations{"en": "On"}), IsActive: true})
	create(t, client, tm.Testimonial{Content: content(tm.Translations{"en": "Off"})})
	if n, err := tm.Active(model.Query[tm.Testimonial]()).Count(client.Context()); err != nil || n != 1 {
		t.Errorf("active = %d, %v", n, err)
	}
}

func TestScopesTestimonialsOrderedByTheOrderColumn(t *testing.T) {
	client := newApp(t, nil)
	second := create(t, client, tm.Testimonial{Content: content(tm.Translations{"en": "Second"}), Order: 2, IsActive: true})
	first := create(t, client, tm.Testimonial{Content: content(tm.Translations{"en": "First"}), Order: 1, IsActive: true})
	create(t, client, tm.Testimonial{Content: content(tm.Translations{"en": "Hidden"})})
	ids, err := tm.Testimonials().Pluck[int64](client.Context(), "id")
	if err != nil || !slices.Equal(ids, []int64{first.ID, second.ID}) {
		t.Errorf("ids = %v, %v", ids, err)
	}
}

func TestRegistersTheLocales(t *testing.T) {
	client := newApp(t, map[string]string{"APP_AVAILABLE_LOCALES": "en, pt_BR"})
	l := tm.From(client.Context()).Locales
	if !slices.Equal(l.Available, []string{"en", "pt_BR"}) || l.Fallback != "en" {
		t.Errorf("locales = %+v", l)
	}
	if l := tm.ParseLocales("", "pt_BR", "pt_BR"); !slices.Equal(l.Available, []string{"pt_BR"}) || l.Fallback != "pt_BR" {
		t.Errorf("APP_LOCALE only = %+v", l)
	}
}

func TestRegistersTheMigrationAndCreatesTheTable(t *testing.T) {
	client := newApp(t, nil)
	if _, err := model.Query[tm.Testimonial]().Count(client.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestTranslationsFallbackAndJSONShape(t *testing.T) {
	tr := tm.Translations{"en": "Great service!", "pt_BR": "Ótimo serviço!"}
	if tr.TranslateWith("es", "en") != "Great service!" || tr.TranslateWith("pt_BR", "en") != "Ótimo serviço!" {
		t.Error("fallback to en")
	}
	only := tm.Translations{"pt_BR": "Ótimo serviço!", "en": ""}
	if only.TranslateWith("es", "en") != "Ótimo serviço!" {
		t.Error("fallback to any")
	}
	if (tm.Translations{}).TranslateWith("en", "en") != "" {
		t.Error("empty")
	}
	var set tm.Translations
	set.Set("pt_BR", "Olá").Set("en", "Hi")
	// The column holds a plain locale → text object, like the PHP package.
	stored, _ := db.NewJSON(set).Value()
	var back map[string]string
	if err := json.Unmarshal([]byte(stored.(string)), &back); err != nil || !maps.Equal(back, map[string]string{"en": "Hi", "pt_BR": "Olá"}) {
		t.Errorf("stored = %v, %v", stored, err)
	}
	if !slices.Equal(set.Locales(), []string{"en", "pt_BR"}) {
		t.Errorf("locales %v", set.Locales())
	}
}
