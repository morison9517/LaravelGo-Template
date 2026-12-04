// 複数の入口(画面・API・コマンド)から呼ばれうる業務処理。ハンドラは薄く保ち、ここに寄せる。
package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

// 完了したタスクを残しておく期間。これより古いものは毎日の定期処理で消える。
const CompletedTaskRetention = 30 * 24 * time.Hour

func CompleteTask(ctx context.Context, task *models.Task) error {
	if task.CompletedAt != nil {
		return nil
	}

	now := date.Now(ctx)
	task.CompletedAt = &now
	if err := model.Save(ctx, task); err != nil {
		return fmt.Errorf("complete task %d: %w", task.ID, err)
	}

	return event.Dispatch(ctx, events.TaskCompleted{TaskID: task.ID, UserID: task.UserID})
}

func ReopenTask(ctx context.Context, task *models.Task) error {
	task.CompletedAt = nil
	if err := model.Save(ctx, task); err != nil {
		return fmt.Errorf("reopen task %d: %w", task.ID, err)
	}

	return nil
}

func PruneCompletedTasks(ctx context.Context) error {
	cutoff := date.Now(ctx).Add(-CompletedTaskRetention)

	if _, err := model.Query[models.Task]().WhereLt("completed_at", cutoff).Delete(ctx); err != nil {
		return fmt.Errorf("prune completed tasks: %w", err)
	}

	return nil
}
