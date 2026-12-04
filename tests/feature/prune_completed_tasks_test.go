package feature_test

import (
	"testing"
	"time"

	"app/actions"
	"app/database/factories"
	"app/tests"
)

func TestPruningRemovesOnlyTasksCompletedLongAgo(t *testing.T) {
	client := tests.New(t)
	old := client.Create(factories.Task.State(factories.CompletedAgo(actions.CompletedTaskRetention + time.Hour)))
	recent := client.Create(factories.Task.State(factories.CompletedAgo(actions.CompletedTaskRetention - time.Hour)))
	open := client.Create(factories.Task)

	if err := actions.PruneCompletedTasks(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&old)
	client.AssertModelExists(&recent)
	client.AssertModelExists(&open)
}
