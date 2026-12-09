// Package testimonial stores customer testimonials for Laravel for Go: name, role, company,
// avatar, rating, a translatable content, an order and an active flag, with Active/Ordered
// scopes and locale fallback.
package testimonial

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
)

// Testimonial is a customer testimonial. Only Content is translatable.
type Testimonial struct {
	ID      int64                 `json:"id"`
	Name    string                `json:"name"`
	Role    *string               `json:"role"`
	Company *string               `json:"company"`
	Avatar  *string               `json:"avatar"` // avatar path or URL, free text
	Content db.JSON[Translations] `json:"content"`
	// Rating is usually 1 to 5; not validated, like the PHP package.
	Rating    *int64     `json:"rating"`
	Order     int64      `json:"order"`
	IsActive  bool       `json:"is_active"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

func (Testimonial) TableName() string { return "testimonials" }

// Active narrows q to active testimonials.
func Active(q *model.Builder[Testimonial]) *model.Builder[Testimonial] {
	return q.WhereEq("is_active", true)
}

// Ordered sorts q by the order column, ascending.
func Ordered(q *model.Builder[Testimonial]) *model.Builder[Testimonial] { return q.OrderBy("order") }

// Testimonials returns the active testimonials in order: the usual query for a page. Add
// conditions before Get.
func Testimonials() *model.Builder[Testimonial] {
	return Ordered(Active(model.Query[Testimonial]()))
}

// Package registers the testimonials migration and the locales.
type Package struct {
	Locales Locales
}

// New returns the package.
func New() *Package { return &Package{Locales: ParseLocales("", "", "")} }

// Register reads the locales from the env and adds the migration.
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	p.Locales = ParseLocales(env.String("APP_AVAILABLE_LOCALES", ""), env.String("APP_LOCALE", ""), env.String("APP_FALLBACK_LOCALE", ""))
	app.Services(p)
	app.Migrations(Migrations...)
	return nil
}

// From returns the registered package.
func From(ctx context.Context) *Package { return laravel.ServicesOf[*Package](ctx) }

// Translate returns the text of locale with the registered fallback locale, then any
// non-empty text. "" when empty.
func Translate(ctx context.Context, t Translations, locale string) string {
	return t.TranslateWith(locale, From(ctx).Locales.Fallback)
}

// Migrations creates testimonials; Register adds it.
var Migrations = []db.Migration{{Name: "2026_12_09_110000_create_testimonials_table", Run: createTable}}

func createTable(ctx context.Context) error {
	return schema.Create(ctx, "testimonials", func(t *schema.Blueprint) {
		t.ID()
		t.String("name")
		t.String("role").Nullable()
		t.String("company").Nullable()
		t.String("avatar").Nullable()
		t.JSON("content")
		t.TinyInteger("rating").Unsigned().Nullable()
		t.Integer("order").Unsigned().Default(0)
		t.Boolean("is_active").Default(true).Index()
		t.Timestamps()
	})
}
