package feature_test

import (
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestTheWelcomePageShowsTheSetupChecks(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertInertia("Welcome").
		AssertProp("laravelVersion", laravel.Version).
		AssertProp("database.ok", true).
		AssertProp("tables.ok", true)
}

func TestTheWelcomePageIsHiddenInProduction(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV": "production",
		"APP_URL": "http://example.com",
		"APP_KEY": "base64:dGVzdC1rZXktdGVzdC1rZXktdGVzdC1rZXktMTIzNDU=",
	}))

	client.Get("/").AssertNotFound()
}
