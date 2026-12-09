![Laravel Go Testimonial](banners/laravel-go-testimonial.png)

# Laravel Go Testimonial

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-testimonial?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-testimonial/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-testimonial/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-testimonial/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-testimonial?style=flat-square)](LICENSE.md)

Customer testimonials for [Laravel for Go](https://go.laravel.com):

- **Testimonials** in a `testimonials` table: name, optional role, company, avatar and rating, an `order` and an `is_active` flag.
- **Translatable content**, stored as a JSON locale map (`{"en":"..","pt_BR":".."}`), the same format as the PHP package, so a database shared with the PHP app reads the same. Name, role and company are not translated.
- **Locale fallback**: the requested locale, then `APP_FALLBACK_LOCALE`, then any non-empty translation.
- **Scopes**: `Active` and `Ordered`, plus `Testimonials()` for both.

Go port of [jeffersongoncalves/laravel-testimonial](https://github.com/jeffersongoncalves/laravel-testimonial).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-testimonial
```

```go
import testimonial "github.com/jeffersongoncalves/laravel-go-testimonial"

laravel.Options{
	Packages: []laravel.Package{testimonial.New()},
}
```

The package registers the `testimonials` migration and the locales. Run the app's migrations.

| Env | Default | |
|---|---|---|
| `APP_AVAILABLE_LOCALES` | empty | Comma list of the locales you translate into, such as `en,pt_BR` |
| `APP_LOCALE` | `en` | The only locale when `APP_AVAILABLE_LOCALES` is empty |
| `APP_FALLBACK_LOCALE` | `en` | Tried when the requested locale has no text |

## Usage

```go
t := testimonial.Testimonial{
	Name:     "John Doe",
	Role:     new("CEO"),
	Company:  new("Acme Inc."),
	Avatar:   new("avatars/john.png"),
	Content:  db.NewJSON(testimonial.Translations{"en": "Great service!", "pt_BR": "Ótimo serviço!"}),
	Rating:   new(int64(5)),
	Order:    1,
	IsActive: true,
}
err := model.Create(ctx, &t)

list, err := testimonial.Testimonials().Get(ctx) // active, by order
for _, t := range list {
	testimonial.Translate(ctx, t.Content.V, "pt_BR") // "Ótimo serviço!", with fallback
	t.Content.V.Get("es")                            // "": exact locale only
}

testimonial.From(ctx).Locales.Available // [en pt_BR] from APP_AVAILABLE_LOCALES
```

`Translations` also has `Set(locale, text)`, `Locales()` and `TranslateWith(locale, fallback)`. `Active(q)` and `Ordered(q)` narrow any `model.Query[testimonial.Testimonial]()`.

## Differences from the PHP package

- spatie/laravel-translatable is replaced by the `Translations` map type: same JSON storage, `Translate(ctx, t, locale)` instead of `getTranslation()`. No automatic "current locale": pass the locale. Missing text is `""`, not `null`.
- The table name is fixed (`testimonials`); PHP lets you rename it in config.
- `available_locales` comes from the `APP_AVAILABLE_LOCALES` env (comma list) instead of the `app.available_locales` config array.
- `avatar` is a plain nullable string, as in PHP: store a path or URL.
- No model factory; create testimonials with `model.Create`. Failures come back as `error`.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
