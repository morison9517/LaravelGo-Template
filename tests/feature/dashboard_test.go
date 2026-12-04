package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheDashboardSummarisesMyTasks(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.CreateMany(2, factories.Task.For("user", user))
	client.Create(factories.Task.For("user", user).State(factories.CompletedTask))
	client.Create(factories.Task)

	client.ActingAs(&user).Get("/dashboard").
		AssertOK().
		AssertProp("stats.open", 2).
		AssertProp("stats.completed", 1).
		AssertProp("recentTasks.1.user_id", user.ID).
		AssertPropMissing("recentTasks.2")
}
