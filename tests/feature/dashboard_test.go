package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestVerifiedUsersCanVisitTheDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("auth.user.email", user.Email).
		AssertPropMissing("auth.user.password").
		AssertProp("sidebarOpen", true)
}

func TestTheSidebarStateCookieIsShared(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).WithCookie("sidebar_state", "false").Get("/dashboard").
		AssertProp("sidebarOpen", false)
}
