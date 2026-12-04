package listeners

import (
	"context"
	"log/slog"

	"app/events"
)

// 完了の後始末をキュー(queue ワーカー)で行う見本。通知・集計・外部APIなど、
// リクエストを待たせたくない処理をここへ寄せる。今はログを1行出すだけ...
type RecordTaskCompletion struct {
	TaskID int64
	UserID int64
}

func QueueTaskCompletion(e events.TaskCompleted) RecordTaskCompletion {
	return RecordTaskCompletion{TaskID: e.TaskID, UserID: e.UserID}
}

func (j RecordTaskCompletion) Handle(ctx context.Context) error {
	slog.InfoContext(ctx, "task completed", "task_id", j.TaskID, "user_id", j.UserID)

	return nil
}
