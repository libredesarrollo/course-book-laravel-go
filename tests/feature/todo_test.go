package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTodosRequireAuthentication(t *testing.T) {
	tests.New(t).Get("/todo").AssertRedirectToRoute("login")
}

func TestTodosAreScopedToTheAuthenticatedUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).Post("/todo/store", url.Values{"name": {"First todo"}}).AssertRedirect("/todo")
	client.ActingAs(&user).Post("/todo/store", url.Values{"name": {"Second todo"}}).AssertRedirect("/todo")

	otherTodo := client.Create(factories.Todo.For("user", other), func(todo *models.Todo) {
		todo.Name = "Other todo"
	})

	client.ActingAs(&user).Get("/todo").
		AssertOK().
		AssertInertia("todo/Index").
		AssertProp("todos.0.name", "First todo").
		AssertProp("todos.0.count", 0).
		AssertProp("todos.1.name", "Second todo").
		AssertProp("todos.1.count", 1)

	client.ActingAs(&user).Put(fmt.Sprintf("/todo/update/%d", otherTodo.ID), url.Values{"name": {"Hacked"}}).
		AssertNotFound()
	client.ActingAs(&user).Delete(fmt.Sprintf("/todo/destroy/%d", otherTodo.ID)).AssertNotFound()
	client.ActingAs(&user).Post(fmt.Sprintf("/todo/status/%d", otherTodo.ID), url.Values{"status": {"1"}}).
		AssertNotFound()
}

func TestTodosRequireAValidName(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/todo").Post("/todo/store", url.Values{"name": {"a"}}).
		AssertRedirectBackWithErrors("name")

	client.ActingAs(&user).Post("/todo/store", url.Values{"name": {"Valid todo"}}).AssertRedirect("/todo")
	client.ActingAs(&user).Get("/todo").AssertProp("todos.0.name", "Valid todo")
}

func TestTodosCanBeUpdatedAndDeleted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	todo := client.Create(factories.Todo.For("user", user))

	client.ActingAs(&user).Put(fmt.Sprintf("/todo/update/%d", todo.ID), url.Values{"name": {"Updated todo"}}).
		AssertRedirect("/todo")
	client.ActingAs(&user).Get("/todo").AssertProp("todos.0.name", "Updated todo")

	client.ActingAs(&user).Delete(fmt.Sprintf("/todo/destroy/%d", todo.ID)).AssertRedirect("/todo")

	count, err := model.Query[models.Todo]().Count(client.Context())
	if err != nil {
		t.Fatalf("counting todos: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected no todos, got %d", count)
	}
}

func TestDestroyWithoutIdDeletesOnlyTheCurrentUsersTodos(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.Create(factories.Todo.For("user", user))
	client.Create(factories.Todo.For("user", user))
	client.Create(factories.Todo.For("user", other))

	client.ActingAs(&user).Delete("/todo/destroy").AssertRedirect("/todo")

	remaining, err := model.Query[models.Todo]().Get(client.Context())
	if err != nil {
		t.Fatalf("listing remaining todos: %v", err)
	}
	if len(remaining) != 1 || remaining[0].UserID != other.ID {
		t.Fatalf("expected only the other user's todo to remain, got %+v", remaining)
	}
}

func TestTodosCanBeReordered(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	first := client.Create(factories.Todo.For("user", user), func(todo *models.Todo) {
		todo.Name = "First"
		todo.Count = 0
	})
	second := client.Create(factories.Todo.For("user", user), func(todo *models.Todo) {
		todo.Name = "Second"
		todo.Count = 1
	})
	third := client.Create(factories.Todo.For("user", user), func(todo *models.Todo) {
		todo.Name = "Third"
		todo.Count = 2
	})

	client.ActingAs(&user).Post("/todo/order", url.Values{
		"ids[]": {fmt.Sprint(third.ID), fmt.Sprint(first.ID), fmt.Sprint(second.ID)},
	}).AssertNoContent()

	client.ActingAs(&user).Get("/todo").
		AssertProp("todos.0.name", "Third").
		AssertProp("todos.1.name", "First").
		AssertProp("todos.2.name", "Second")
}

func TestTodoStatusCanBeToggled(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TODO_STATUS_ERROR_RATE": "0"}))
	user := client.Create(factories.User)
	todo := client.Create(factories.Todo.For("user", user))

	client.ActingAs(&user).Post(fmt.Sprintf("/todo/status/%d", todo.ID), url.Values{"status": {"1"}}).
		AssertRedirect("/todo")
	client.ActingAs(&user).Get("/todo").AssertProp("todos.0.status", true)

	client.ActingAs(&user).Post(fmt.Sprintf("/todo/status/%d", todo.ID), url.Values{"status": {"0"}}).
		AssertRedirect("/todo")
	client.ActingAs(&user).Get("/todo").AssertProp("todos.0.status", false)
}

func TestTodoStatusReportsValidationErrors(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TODO_STATUS_ERROR_RATE": "100"}))
	user := client.Create(factories.User)
	todo := client.Create(factories.Todo.For("user", user))

	client.ActingAs(&user).From("/todo").
		Post(fmt.Sprintf("/todo/status/%d", todo.ID), url.Values{"status": {"1"}}).
		AssertRedirectBackWithErrors("status")

	client.ActingAs(&user).Get("/todo").AssertProp("todos.0.status", false)
}
