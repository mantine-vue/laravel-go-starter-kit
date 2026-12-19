package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestTheForgotPasswordScreenRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/forgot-password").AssertOK().AssertInertia("auth/ForgotPassword")
}

func TestUsersCanResetTheirPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.From("/forgot-password").Post("/forgot-password", url.Values{"email": {user.Email}}).
		AssertRedirect("/forgot-password").
		AssertSessionPresent("status")

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want 1", len(sent))
	}

	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.Get(link.RequestURI()).
		AssertOK().
		AssertInertia("auth/ResetPassword").
		AssertProp("email", user.Email)

	client.Post("/reset-password", url.Values{
		"token":                 {strings.TrimPrefix(link.Path, "/reset-password/")},
		"email":                 {user.Email},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/login")

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"new-password"}}).
		AssertAuthenticatedAs(&user)
}

func TestAnInvalidResetTokenIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/reset-password/invalid").Post("/reset-password", url.Values{
		"token":                 {"invalid"},
		"email":                 {user.Email},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertInvalid("email")
}
