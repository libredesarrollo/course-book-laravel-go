package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	TodoStatusErrorRate int
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		TodoStatusErrorRate: env.Int("TODO_STATUS_ERROR_RATE", 70),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
