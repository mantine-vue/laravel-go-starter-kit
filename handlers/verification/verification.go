// Package verification asks users to verify their email address.
package verification

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/models"
)

// Notice asks the user to open the link in their inbox.
func Notice(r *web.Request) *web.Response {
	if r.User[models.User]().HasVerifiedEmail() {
		return auth.RedirectIntendedRoute("dashboard")
	}

	return inertia.Render("auth/VerifyEmail", inertia.Props{
		"status": r.Session().Get("status"),
	})
}

// Send emails a new verification link.
func Send(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.HasVerifiedEmail() {
		return auth.RedirectIntendedRoute("dashboard")
	}

	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "verification-link-sent")

	return web.Back()
}

// Verify handles the signed link from the verification email.
func Verify(r *web.Request) *web.Response {
	_, err := auth.VerifyEmail[models.User](r)
	switch {
	case errors.Is(err, urls.ErrExpired), errors.Is(err, urls.ErrInvalidSignature),
		errors.Is(err, auth.ErrInvalidVerificationLink):
		inertia.Flash(r, "toast", map[string]string{
			"type":    "error",
			"message": "That verification link has expired or is invalid. Please request a new one.",
		})

		return web.RedirectRoute("verification.notice")
	case err != nil:
		return web.Fail(err)
	}

	return auth.RedirectIntended("/dashboard?verified=1")
}
