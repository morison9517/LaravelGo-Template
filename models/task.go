package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Task struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	Title       string     `json:"title"`
	Notes       *string    `json:"notes"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func OwnedBy(userID int64) func(*model.Builder[Task]) *model.Builder[Task] {
	return func(q *model.Builder[Task]) *model.Builder[Task] {
		return q.WhereEq("user_id", userID)
	}
}

func Open(q *model.Builder[Task]) *model.Builder[Task] {
	return q.WhereNull("completed_at")
}

func Completed(q *model.Builder[Task]) *model.Builder[Task] {
	return q.WhereNotNull("completed_at")
}

// 他人のタスクは 403 ではなく 404。「そのIDが存在する」ことすら漏らさない...
func ManageTask(task *Task) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID != task.UserID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
