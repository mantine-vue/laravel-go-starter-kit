// Package twofactor handles two-factor authentication: the challenge at login,
// and turning it on and off from the security page.
package twofactor

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Code is a code from the user's authenticator app. The challenge also accepts
// a recovery code.
type Code struct {
	Code string `json:"code"`
}

func (f *Code) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required))
}

// ShowChallenge asks a user who entered their password for a code.
func ShowChallenge(r *web.Request) *web.Response {
	user, err := auth.ChallengedUser[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	if user == nil {
		return web.RedirectRoute("login")
	}

	return inertia.Render("auth/TwoFactorChallenge")
}

// Challenge checks the code and finishes logging the user in.
func Challenge(r *web.Request) *web.Response {
	form, err := r.Validate[Code]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.CompleteTwoFactorChallenge(r, form.Code); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

// Enable starts setup. Two-factor authentication stays off until the user
// confirms a code.
func Enable(r *web.Request) *web.Response {
	if err := auth.EnableTwoFactor(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Confirm finishes setup with a code from the user's authenticator app.
func Confirm(r *web.Request) *web.Response {
	form, err := r.Validate[Code]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.ConfirmTwoFactor(r, form.Code); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Disable turns two-factor authentication off, or cancels setup.
func Disable(r *web.Request) *web.Response {
	if err := auth.DisableTwoFactor(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// The security page fetches the QR code, setup key and recovery codes as JSON
// when it shows them. As page props, they'd stay in the browser's history.

// QRCode returns the pending setup's QR code.
func QRCode(r *web.Request) *web.Response {
	setup, err := auth.PendingTwoFactorSetup(r)
	if err != nil {
		return web.Fail(err)
	}

	if setup == nil {
		return web.Abort(http.StatusNotFound)
	}

	svg, err := setup.QRCodeSVG()
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"svg": svg})
}

// SecretKey returns the pending setup's key, for users who can't scan the
// QR code.
func SecretKey(r *web.Request) *web.Response {
	setup, err := auth.PendingTwoFactorSetup(r)
	if err != nil {
		return web.Fail(err)
	}

	if setup == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.JSON(map[string]string{"secretKey": setup.Secret()})
}

// RecoveryCodes returns the user's unused recovery codes.
func RecoveryCodes(r *web.Request) *web.Response {
	credentials := r.User[models.User]().TwoFactorCredentials()
	if credentials == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.JSON(credentials.RecoveryCodes())
}

// RegenerateRecoveryCodes replaces all of the user's recovery codes.
func RegenerateRecoveryCodes(r *web.Request) *web.Response {
	if err := auth.RegenerateRecoveryCodes(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
