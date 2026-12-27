package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func createTwoFactorUser(t *testing.T, client *laraveltest.Client) (models.User, auth.TwoFactorCredentials) {
	t.Helper()

	credentials, err := auth.GenerateTwoFactorCredentials(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	user := client.Create(factories.User, func(u *models.User) {
		u.TwoFactor = new(crypt.NewEncrypted(credentials))
	})

	return user, credentials
}

func TestTheChallengeNeedsAPendingLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/two-factor-challenge").AssertRedirect("/login")
}

func TestUsersCanLogInWithAnAuthenticationCode(t *testing.T) {
	client := tests.New(t)
	user, credentials := createTwoFactorUser(t, client)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/two-factor-challenge").
		AssertGuest()

	client.Get("/two-factor-challenge").AssertOK().AssertInertia("auth/TwoFactorChallenge")

	client.Post("/two-factor-challenge", url.Values{"code": {credentials.CurrentCode(client.Context())}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestARecoveryCodeLogsInOnce(t *testing.T) {
	client := tests.New(t)
	user, credentials := createTwoFactorUser(t, client)
	login := url.Values{"email": {user.Email}, "password": {"password"}}
	code := url.Values{"code": {credentials.RecoveryCodes()[0]}}

	client.Post("/login", login)
	client.Post("/two-factor-challenge", code).AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)

	other := client.NewBrowser()
	other.Post("/login", login)
	other.From("/two-factor-challenge").Post("/two-factor-challenge", code).AssertInvalid("code").AssertGuest()
}

func TestUsersCannotLogInWithAWrongCode(t *testing.T) {
	client := tests.New(t)
	user, _ := createTwoFactorUser(t, client)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})

	client.From("/two-factor-challenge").Post("/two-factor-challenge", url.Values{"code": {"wrong-code"}}).
		AssertRedirect("/two-factor-challenge").
		AssertInvalid("code").
		AssertGuest()
}

func TestUsersCanEnableTwoFactor(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PasswordConfirmed().Get("/settings/security").AssertProp("twoFactorEnabled", false)

	setup := client.ActingAs(&user).From("/settings/security").Post("/user/two-factor-authentication", nil)
	setup.AssertRedirect("/settings/security")

	client.ActingAs(&user).Get("/user/two-factor-qr-code").AssertOK().AssertSee("svg")
	client.ActingAs(&user).Get("/user/two-factor-secret-key").AssertOK().AssertSee("secretKey")

	client.ActingAs(&user).From("/settings/security").
		Post("/user/confirmed-two-factor-authentication", url.Values{"code": {"wrong-code"}}).
		AssertInvalid("code")

	client.Refresh(&user)
	if auth.HasTwoFactor(&user) {
		t.Fatal("two-factor authentication is on before the user confirmed a code")
	}

	client.ActingAs(&user).From("/settings/security").
		Post("/user/confirmed-two-factor-authentication", url.Values{"code": {setup.TwoFactorCode()}}).
		AssertRedirect("/settings/security").
		AssertValid()

	client.Refresh(&user)
	if !auth.HasTwoFactor(&user) {
		t.Fatal("two-factor authentication is off after the user confirmed a code")
	}

	client.ActingAs(&user).Get("/settings/security").AssertProp("twoFactorEnabled", true)
}

func TestUsersCanRegenerateTheirRecoveryCodes(t *testing.T) {
	client := tests.New(t)
	user, credentials := createTwoFactorUser(t, client)
	old := credentials.RecoveryCodes()[0]

	client.ActingAs(&user).PasswordConfirmed().Get("/user/two-factor-recovery-codes").AssertOK().AssertSee(old)

	client.ActingAs(&user).From("/settings/security").Post("/user/two-factor-recovery-codes", nil).
		AssertRedirect("/settings/security")

	client.Refresh(&user)
	client.ActingAs(&user).Get("/user/two-factor-recovery-codes").AssertOK().
		AssertSee(user.TwoFactorCredentials().RecoveryCodes()[0]).
		AssertDontSee(old)
}

func TestUsersCanDisableTwoFactor(t *testing.T) {
	client := tests.New(t)
	user, _ := createTwoFactorUser(t, client)

	client.ActingAs(&user).PasswordConfirmed().From("/settings/security").
		Delete("/user/two-factor-authentication").
		AssertRedirect("/settings/security")

	client.Refresh(&user)
	if auth.HasTwoFactor(&user) {
		t.Fatal("two-factor authentication is still on")
	}
}

func TestTwoFactorSettingsNeedAConfirmedPassword(t *testing.T) {
	client := tests.New(t)
	user, _ := createTwoFactorUser(t, client)

	client.ActingAs(&user).Get("/user/two-factor-recovery-codes").AssertRedirect("/user/confirm-password")
	client.ActingAs(&user).Post("/user/two-factor-recovery-codes", nil).AssertRedirect("/user/confirm-password")
	client.ActingAs(&user).Delete("/user/two-factor-authentication").AssertRedirect("/user/confirm-password")

	client.Refresh(&user)
	if !auth.HasTwoFactor(&user) {
		t.Fatal("two-factor authentication was turned off without a confirmed password")
	}
}
