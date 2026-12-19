package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheProfilePageRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/profile").AssertOK().AssertInertia("settings/Profile")
}

func TestUsersCanUpdateTheirProfile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Patch("/settings/profile", url.Values{
		"name":  {"New Name"},
		"email": {"new@example.com"},
	}).AssertRedirect("/settings/profile")

	updated := client.Find[models.User](user.ID)
	if updated.Name != "New Name" || updated.Email != "new@example.com" {
		t.Fatalf("profile is %q <%s>, want New Name <new@example.com>", updated.Name, updated.Email)
	}

	if updated.HasVerifiedEmail() {
		t.Fatal("a changed email should need verifying again")
	}
}

func TestKeepingTheSameEmailKeepsItVerified(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Patch("/settings/profile", url.Values{
		"name":  {"New Name"},
		"email": {user.Email},
	}).AssertRedirect("/settings/profile")

	if updated := client.Find[models.User](user.ID); !updated.HasVerifiedEmail() {
		t.Fatal("an unchanged email lost its verification")
	}
}

func TestUsersCanDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).DeleteJSON("/settings/profile", map[string]string{"password": "password"}).AssertRedirect("/")

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID})
}

func TestDeletingAnAccountNeedsTheCorrectPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		DeleteJSON("/settings/profile", map[string]string{"password": "wrong-password"}).
		AssertInvalid("password")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID})
}

func TestTheSecurityPageNeedsAConfirmedPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/security").AssertRedirect("/user/confirm-password")
}

func TestUsersCanConfirmTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/user/confirm-password").AssertOK().AssertInertia("auth/ConfirmPassword")

	client.ActingAs(&user).From("/user/confirm-password").
		Post("/user/confirm-password", url.Values{"password": {"wrong-password"}}).
		AssertInvalid("password")

	client.ActingAs(&user).Post("/user/confirm-password", url.Values{"password": {"password"}}).
		AssertRedirect("/dashboard")

	client.ActingAs(&user).Get("/settings/security").AssertOK().AssertInertia("settings/Security")
}

func TestUsersCanUpdateTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	confirmed := map[string]any{"auth.password_confirmed_at": time.Now().Unix()}

	client.ActingAs(&user).WithSession(confirmed).From("/settings/security").Put("/settings/password", url.Values{
		"current_password":      {"password"},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/settings/security").AssertValid()

	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"new-password"}}).
		AssertAuthenticatedAs(&user)
}

func TestUpdatingAPasswordNeedsTheCurrentPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/security").Put("/settings/password", url.Values{
		"current_password":      {"wrong-password"},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/settings/security").AssertInvalid("current_password")
}

func TestTheAppearancePageRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/appearance").AssertOK().AssertInertia("settings/Appearance")
}
