package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/confirmation"
	"app/handlers/passwords"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/twofactor"
	"app/handlers/verification"
	"app/handlers/welcome"
)

// The paths here are mirrored by the route helpers in resources/js/routes.
func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")

		route.Get("/two-factor-challenge", twofactor.ShowChallenge).Name("two-factor.challenge")
		route.Post("/two-factor-challenge", twofactor.Challenge).Name("two-factor.challenge.store")

		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store).Name("register.store")

		route.Get("/forgot-password", passwords.Create).Name("password.request")
		route.Post("/forgot-password", passwords.Email).Name("password.email").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-email"))
		route.Get("/reset-password/{token}", passwords.Edit).Name("password.reset")
		route.Post("/reset-password", passwords.Update).Name("password.update")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/email/verify", verification.Notice).Name("verification.notice")
		route.Post("/email/verification-notification", verification.Send).Name("verification.send").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-send"))
		route.Get("/email/verify/{id}/{hash}", verification.Verify).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))

		route.Get("/user/confirm-password", confirmation.Show).Name("password.confirm")
		route.Post("/user/confirm-password", confirmation.Store).Name("password.confirm.store").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-confirm"))

		route.Redirect("/settings", "/settings/profile")
		route.Get("/settings/profile", settings.EditProfile).Name("profile.edit")
		route.Patch("/settings/profile", settings.UpdateProfile).Name("profile.update")
	})

	route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
		route.Inertia("/dashboard", "Dashboard").Name("dashboard")

		route.Delete("/settings/profile", settings.DestroyProfile).Name("profile.destroy")
		route.Put("/settings/password", settings.UpdatePassword).Name("user-password.update").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-update"))
		route.Inertia("/settings/appearance", "settings/Appearance").Name("appearance.edit")

		route.Middleware(auth.RequirePassword{}).Group(func(route *routing.Router) {
			route.Get("/settings/security", settings.EditSecurity).Name("security.edit")

			route.Post("/user/two-factor-authentication", twofactor.Enable).Name("two-factor.enable")
			route.Delete("/user/two-factor-authentication", twofactor.Disable).Name("two-factor.disable")
			route.Post("/user/confirmed-two-factor-authentication", twofactor.Confirm).Name("two-factor.confirm")
			route.Get("/user/two-factor-qr-code", twofactor.QRCode).Name("two-factor.qr-code")
			route.Get("/user/two-factor-secret-key", twofactor.SecretKey).Name("two-factor.secret-key")
			route.Get("/user/two-factor-recovery-codes", twofactor.RecoveryCodes).Name("two-factor.recovery-codes")
			route.Post("/user/two-factor-recovery-codes", twofactor.RegenerateRecoveryCodes).
				Name("two-factor.regenerate-recovery-codes")
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
