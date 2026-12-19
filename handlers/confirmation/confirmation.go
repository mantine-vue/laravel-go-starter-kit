// Package confirmation asks for the user's password again before they open
// a sensitive page, then remembers the confirmation for a few hours.
package confirmation

import (
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

const (
	// confirmedAtKey is the session key that holds the Unix time of the
	// user's last password confirmation.
	confirmedAtKey = "auth.password_confirmed_at"

	// intendedKey is the session key that auth.RedirectIntended reads.
	intendedKey = "url.intended"
)

// RequirePassword sends users who haven't confirmed their password within
// Timeout to the confirm password page. Timeout defaults to three hours.
type RequirePassword struct {
	Timeout time.Duration
}

func (m RequirePassword) Handle(r *web.Request, next web.Next) *web.Response {
	timeout := m.Timeout
	if timeout == 0 {
		timeout = 3 * time.Hour
	}

	if at, ok := r.Session().Value[int64](confirmedAtKey); ok && time.Since(time.Unix(at, 0)) < timeout {
		return next(r)
	}

	if r.Method == http.MethodGet {
		r.Session().Put(intendedKey, r.FullURL())
	}

	return web.RedirectRoute("password.confirm")
}

type ConfirmPassword struct {
	Password string `json:"password"`
}

func (f *ConfirmPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

// Show asks for the password.
func Show(r *web.Request) *web.Response {
	return inertia.Render("auth/ConfirmPassword")
}

// Store checks the password and returns the user to the page they wanted.
func Store(r *web.Request) *web.Response {
	if _, err := r.Validate[ConfirmPassword](); err != nil {
		return web.Fail(err)
	}

	r.Session().Put(confirmedAtKey, time.Now().Unix())

	return auth.RedirectIntendedRoute("dashboard")
}
