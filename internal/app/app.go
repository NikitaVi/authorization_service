package app

import (
	grpcapp "github.com/NikitaVi/authorization-service/internal/app/grpc"
	"github.com/NikitaVi/authorization-service/internal/repo/pg"
	"github.com/NikitaVi/authorization-service/internal/services/auth"
	"log/slog"
	"time"
)

type App struct {
	GRPCServer *grpcapp.App
}

func NewApp(log *slog.Logger, grpcPort int, tokenTTL time.Duration, dsn string) *App {
	repo, err := pg.NewRepo(dsn)
	if err != nil {
		panic(err)
	}

	authService := auth.NewAuth(log, repo, repo, repo, tokenTTL)

	grpcApp := grpcapp.NewApp(log, grpcPort, authService)

	return &App{
		GRPCServer: grpcApp,
	}
}
