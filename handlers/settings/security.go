package settings

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// passwordRules describes the password rules to password managers, through
// the passwordrules attribute on the new password inputs.
const passwordRules = "minlength: 8;"

type PasswordUpdate struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *PasswordUpdate) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

// EditSecurity shows the security page.
func EditSecurity(r *web.Request) *web.Response {
	return inertia.Render("settings/Security", inertia.Props{
		"passwordRules":    passwordRules,
		"twoFactorEnabled": auth.HasTwoFactor(r.User[models.User]()),
	})
}

// UpdatePassword changes the password and logs out the user's other devices.
func UpdatePassword(r *web.Request) *web.Response {
	form, err := r.Validate[PasswordUpdate]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", toast("success", "Password updated."))

	return web.Back()
}
