package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/mail"
)

type User struct {
	ID              int64                                       `json:"id"`
	Name            string                                      `json:"name"`
	Email           string                                      `json:"email"`
	EmailVerifiedAt *time.Time                                  `json:"email_verified_at"`
	Password        string                                      `json:"-"`
	RememberToken   *string                                     `json:"-"`
	TwoFactor       *crypt.Encrypted[auth.TwoFactorCredentials] `json:"-"`
	CreatedAt       time.Time                                   `json:"created_at"`
	UpdatedAt       time.Time                                   `json:"updated_at"`
}

var (
	_ auth.Authenticatable          = User{}
	_ auth.MustVerifyEmail          = User{}
	_ auth.TwoFactorAuthenticatable = User{}
)

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

// HasVerifiedEmail reports whether the user opened their verification link.
func (u User) HasVerifiedEmail() bool {
	return u.EmailVerifiedAt != nil
}

// EmailForVerification is the address that verification links are sent to.
func (u User) EmailForVerification() string {
	return u.Email
}

// TwoFactorAccount is the name shown in the user's authenticator app.
func (u User) TwoFactorAccount() string {
	return u.Email
}

// TwoFactorCredentials returns nil until the user confirms two-factor setup.
func (u User) TwoFactorCredentials() *auth.TwoFactorCredentials {
	if u.TwoFactor == nil {
		return nil
	}

	return &u.TwoFactor.Value
}

// MailAddress is where password reset and verification emails go.
func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
