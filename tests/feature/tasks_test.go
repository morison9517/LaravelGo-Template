package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreSentToLoginFromTasks(t *testing.T) {
	client := tests.New(t)

	client.Get("/tasks").AssertRedirect("/login")
	client.Post("/tasks", url.Values{"title": {"x"}}).AssertRedirect("/login")
	client.AssertDatabaseCount("tasks", 0)
}

func TestTheTaskListShowsOnlyMyOpenTasksByDefault(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	open := client.Create(factories.Task.For("user", user))
	client.Create(factories.Task.For("user", user).State(factories.CompletedTask))
	client.Create(factories.Task)

	client.ActingAs(&user).Get("/tasks").
		AssertOK().
		AssertInertia("Tasks/Index").
		AssertProp("tasks.total", 1).
		AssertProp("tasks.data.0.id", open.ID).
		AssertProp("filters.status", "open")
}

func TestTheTaskListCanBeFilteredByStatus(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Task.For("user", user))
	done := client.Create(factories.Task.For("user", user).State(factories.CompletedTask))
	client = client.ActingAs(&user)

	client.Get("/tasks?status=completed").AssertProp("tasks.total", 1).AssertProp("tasks.data.0.id", done.ID)
	client.Get("/tasks?status=all").AssertProp("tasks.total", 2)
	client.Get("/tasks?status=bogus").AssertOK().AssertProp("filters.status", "open").AssertProp("tasks.total", 1)
}

func TestTheTaskListIsPaginated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.CreateMany(12, factories.Task.For("user", user))
	client = client.ActingAs(&user)

	client.Get("/tasks").AssertProp("tasks.last_page", 2).AssertProp("tasks.to", 10)
	client.Get("/tasks?page=2").AssertProp("tasks.current_page", 2).AssertProp("tasks.to", 12)
}

func TestUsersCanCreateATask(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/tasks", url.Values{"title": {"  請求書を送る  "}, "notes": {""}}).
		AssertRedirect("/tasks")

	client.AssertDatabaseHas("tasks", db.Values{"user_id": user.ID, "title": "請求書を送る", "notes": nil, "completed_at": nil})
}

func TestCreatingATaskValidatesItsInput(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	client.From("/tasks/create").Post("/tasks", url.Values{"title": {""}}).AssertRedirectBackWithErrors("title")
	client.From("/tasks/create").Post("/tasks", url.Values{"title": {strings.Repeat("あ", 256)}}).AssertRedirectBackWithErrors("title")
	client.From("/tasks/create").Post("/tasks", url.Values{"title": {"ok"}, "notes": {strings.Repeat("あ", 2001)}}).AssertRedirectBackWithErrors("notes")
	client.AssertDatabaseCount("tasks", 0)
}

func TestUsersCanEditAndUpdateTheirTask(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	task := client.Create(factories.Task.For("user", user))
	path := fmt.Sprintf("/tasks/%d", task.ID)
	client = client.ActingAs(&user)

	client.Get(path+"/edit").AssertOK().AssertInertia("Tasks/Edit").AssertProp("task.id", task.ID)
	client.Put(path, url.Values{"title": {"新しいタイトル"}, "notes": {"メモ"}}).AssertRedirect("/tasks")

	client.AssertDatabaseHas("tasks", db.Values{"id": task.ID, "title": "新しいタイトル", "notes": "メモ"})
}

func TestUsersCanDeleteTheirTask(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	task := client.Create(factories.Task.For("user", user))

	client.ActingAs(&user).From("/tasks?page=2").Delete(fmt.Sprintf("/tasks/%d", task.ID)).AssertRedirect("/tasks?page=2")

	client.AssertModelMissing(&task)
}

func TestOtherUsersTasksAreNotFound(t *testing.T) {
	client := tests.New(t)
	intruder := client.Create(factories.User)
	task := client.Create(factories.Task)
	path := fmt.Sprintf("/tasks/%d", task.ID)
	client = client.ActingAs(&intruder)

	client.Get(path + "/edit").AssertNotFound()
	client.Put(path, url.Values{"title": {"乗っ取り"}}).AssertNotFound()
	client.Delete(path).AssertNotFound()
	client.Post(path+"/completion", nil).AssertNotFound()

	client.AssertDatabaseHas("tasks", db.Values{"id": task.ID, "title": task.Title, "completed_at": nil})
}
