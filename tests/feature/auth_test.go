package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreRedirectedToTheLoginPage(t *testing.T) {
	tests.New(t).Get("/dashboard").AssertRedirect("/login")
}

func TestUsersCanRegister(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Andrés"},
		"email":                 {"andres@example.com"},
		"password":              {"secret-password"},
		"password_confirmation": {"secret-password"},
	}).AssertRedirect("/dashboard").AssertAuthenticated()

	client.Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("auth.user.name", "Andrés").
		AssertProp("auth.user.email", "andres@example.com")
}

func TestRegistrationRequiresAUniqueEmailAndConfirmedPassword(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(user *models.User) {
		user.Email = "andres@example.com"
	})

	client.From("/register").Post("/register", url.Values{
		"name":                  {"Andrés"},
		"email":                 {"andres@example.com"},
		"password":              {"secret-password"},
		"password_confirmation": {"different-password"},
	}).AssertRedirectBackWithErrors("email", "password")
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)

	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard")
}

func TestUsersCannotLogInWithAnInvalidPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"wrong-password"},
	}).AssertRedirectBackWithErrors("email").AssertGuest()
}

func TestAuthenticatedUsersAreRedirectedAwayFromTheLoginPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/login").AssertRedirect("/dashboard")
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertAuthenticatedAs(&user)

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
}
