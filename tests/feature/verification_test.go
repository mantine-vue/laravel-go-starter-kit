package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheVerificationNoticeRendersForUnverifiedUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/email/verify").AssertOK().AssertInertia("auth/VerifyEmail")
}

func TestVerifiedUsersSkipTheVerificationNotice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/email/verify").AssertRedirect("/dashboard")
}

func TestUnverifiedUsersAreSentToTheVerificationNotice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/dashboard").AssertRedirect("/email/verify")
}

func TestUsersCanVerifyTheirEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).From("/email/verify").Post("/email/verification-notification", nil).
		AssertRedirect("/email/verify").
		AssertSessionHas("status", "verification-link-sent")

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want 1", len(sent))
	}

	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get(link.RequestURI()).AssertRedirect("/dashboard?verified=1")

	if verified := client.Find[models.User](user.ID); !verified.HasVerifiedEmail() {
		t.Fatal("the user's email is not verified")
	}
}

func TestATamperedVerificationLinkIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/email/verify/1/wrong-hash").AssertRedirect("/email/verify")

	if unverified := client.Find[models.User](user.ID); unverified.HasVerifiedEmail() {
		t.Fatal("the user's email was verified by a tampered link")
	}
}
