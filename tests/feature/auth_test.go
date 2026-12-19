package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheLoginScreenRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("auth/Login").AssertProp("canResetPassword", true)
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestUsersCanBeRemembered(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}, "remember": {"on"}}).
		AssertRedirect("/dashboard").
		AssertCookiePresent("remember_web")
}

func TestUsersCannotLogInWithTheWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
		AssertRedirect("/login").
		AssertInvalid("email").
		AssertGuest()
}

func TestLoginAttemptsAreThrottled(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}})
	}

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
}

func TestLoggedInUsersAreSentAwayFromTheLoginScreen(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/login").AssertRedirect("/dashboard")
}
