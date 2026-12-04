package seeders

import (
	"context"

	"go.laravel.com/factory"
	"go.laravel.com/hash"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

// 手元で画面を触るためのデータ。test@example.com / password でログインできる。
// Seed を固定しているので、何度作り直しても同じ内容になる...
func database(ctx context.Context) error {
	ctx = factory.WithFaker(ctx, &factory.Faker{Hasher: hash.From(ctx), Seed: 42})

	user, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	})
	if err != nil {
		return err
	}

	owned := factories.Task.For("user", user)
	if _, err := owned.CreateMany(ctx, 18); err != nil {
		return err
	}

	_, err = owned.State(factories.CompletedTask).CreateMany(ctx, 6)

	return err
}
