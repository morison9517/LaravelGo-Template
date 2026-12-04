package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/listeners"
	"app/tests"
)

func TestCompletingATaskQueuesItsFollowUp(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	user := client.Create(factories.User)
	task := client.Create(factories.Task.For("user", user))

	client.ActingAs(&user).From("/tasks?status=all").
		Post(fmt.Sprintf("/tasks/%d/completion", task.ID), nil).
		AssertRedirect("/tasks?status=all")

	client.AssertDatabaseMissing("tasks", db.Values{"id": task.ID, "completed_at": nil})
	queued.AssertPushed(func(job queuetest.Job[listeners.RecordTaskCompletion]) bool {
		return job.Job.TaskID == task.ID && job.Job.UserID == user.ID
	})
}

func TestCompletingAnAlreadyCompletedTaskDoesNothing(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	user := client.Create(factories.User)
	task := client.Create(factories.Task.For("user", user).State(factories.CompletedTask))

	client.ActingAs(&user).From("/tasks").Post(fmt.Sprintf("/tasks/%d/completion", task.ID), nil).AssertRedirect("/tasks")

	queued.AssertNothingPushed()
}

func TestATaskCanBeReopened(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	task := client.Create(factories.Task.For("user", user).State(factories.CompletedTask))

	client.ActingAs(&user).From("/tasks").Delete(fmt.Sprintf("/tasks/%d/completion", task.ID)).AssertRedirect("/tasks")

	client.AssertDatabaseHas("tasks", db.Values{"id": task.ID, "completed_at": nil})
}

func TestTheCompletionFollowUpSucceeds(t *testing.T) {
	client := tests.New(t)

	client.Attempt(listeners.RecordTaskCompletion{TaskID: 1, UserID: 1}).AssertSucceeded()
}
