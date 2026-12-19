// Package settings handles the profile, security and appearance pages.
package settings

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ProfileUpdate struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *ProfileUpdate) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			rule.Max(255),
			model.Unique[models.User]().Ignore(r.User[models.User]()),
		),
	), nil
}

type ProfileDelete struct {
	Password string `json:"password"`
}

func (f *ProfileDelete) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

// EditProfile shows the profile page.
func EditProfile(r *web.Request) *web.Response {
	return inertia.Render("settings/Profile", inertia.Props{
		"mustVerifyEmail": true,
		"status":          r.Session().Get("status"),
	})
}

// UpdateProfile saves the user's name and email. A new email address must be
// verified again.
func UpdateProfile(r *web.Request) *web.Response {
	form, err := r.Validate[ProfileUpdate]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	values := db.Values{"name": form.Name}

	if form.Email != user.Email {
		values["email"] = form.Email
		values["email_verified_at"] = nil
	}

	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", toast("success", "Profile updated."))

	return web.RedirectRoute("profile.edit")
}

// DestroyProfile deletes the account once the user confirms their password.
func DestroyProfile(r *web.Request) *web.Response {
	if _, err := r.Validate[ProfileDelete](); err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/")
}

// toast builds the flash value that resources/js/lib/flashToast.ts shows.
func toast(kind, message string) map[string]string {
	return map[string]string{"type": kind, "message": message}
}
