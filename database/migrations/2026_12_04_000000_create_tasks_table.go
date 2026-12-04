package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTasksTable(ctx context.Context) error {
	return schema.Create(ctx, "tasks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.Text("notes").Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "completed_at")
	})
}
