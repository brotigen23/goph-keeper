//go:build wireinject
// +build wireinject

package http

import (
	"time"

	"github.com/brotigen23/goph-keeper/auth/internal/infrastructure/repository/memory"
	"github.com/brotigen23/goph-keeper/auth/internal/transport/http/jwt"
	"github.com/brotigen23/goph-keeper/auth/internal/usecase"
	"github.com/google/wire"
)

func ProvideJWTService(key string, ttl time.Duration) jwt.Service {
	return jwt.New(key, jwt.WithTTL(ttl))
}
func WireInitHandler(jwtKey string, jwtTTL time.Duration) *handler {
	wire.Build(

		// repo
		// TODO: Подключить БД с миграциями, стабильными ID и уникальными логинами.
		// Проверить сохранность учётных записей после перезапуска.
		memory.New,
		// usecases
		usecase.NewCreateUserUseCase,
		usecase.NewVerifyUserUseCase,
		// controllers
		NewController,
		ProvideJWTService,

		newHandler,
	)
	return nil
}
