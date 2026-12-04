package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions"
)

// 本番では scheduler コンテナが毎分これを見て、時刻が来たものを実行する(compose.prod.yml)。
// 中身は名前付きの関数にしておく。テストから直接呼べるように...
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("prune-completed-tasks", actions.PruneCompletedTasks).Daily()
}
