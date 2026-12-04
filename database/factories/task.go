package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var Task = factory.New(func(fake *factory.Faker) models.Task {
	return models.Task{
		Title: fake.Pick(
			"企画書のたたき台を作る", "週次ミーティングの議題をまとめる", "請求書を送る",
			"本番のバックアップを確認する", "レビュー依頼に返信する", "依存パッケージを更新する",
			"問い合わせに回答する", "README を見直す", "負荷試験の結果をまとめる", "新メンバーの環境構築を手伝う",
		),
	}
}).For("user", User)

func CompletedTask(fake *factory.Faker, task *models.Task) {
	task.CompletedAt = new(fake.Past(7 * 24 * time.Hour))
}

func CompletedAgo(age time.Duration) func(*factory.Faker, *models.Task) {
	return func(fake *factory.Faker, task *models.Task) {
		task.CompletedAt = new(fake.Now().Add(-age))
	}
}
