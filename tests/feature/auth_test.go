package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestTheLoginPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestUsersCanRegisterAndLandOnTheDashboard(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Taro"},
		"email":                 {"Taro@Example.com"},
		"password":              {"password-123"},
		"password_confirmation": {"password-123"},
	}).AssertRedirect("/dashboard").AssertOK().AssertInertia("Dashboard").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"email": "taro@example.com"})
}

func TestRegistrationRejectsATakenEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/register").Post("/register", url.Values{
		"name":                  {"Someone"},
		"email":                 {user.Email},
		"password":              {"password-123"},
		"password_confirmation": {"password-123"},
	}).AssertRedirectBackWithErrors("email").AssertGuest()
}

func TestUsersCanLogInAndOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
}

func TestAWrongPasswordIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestLoginLocksAfterFiveFailures(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}})
	}

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()

	client.Travel(16 * time.Minute)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestTheDashboardIsForLoggedInUsersOnly(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")

	user := client.Create(factories.User)
	client.ActingAs(&user).Get("/dashboard").AssertOK().AssertInertia("Dashboard")
}

func TestUnknownPagesShowTheErrorPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/no-such-page").AssertNotFound().AssertInertia("Error")
}
