package usecase

import (
	"ChatGo/internal/entities"
	"context"
)

type App struct {
	repo Repo
}

func New(repo Repo) App {
	return App{
		repo: repo,
	}
}

type Repo interface {
	GetHistoryMessages(ctx context.Context) ([]entities.Message, error)
	AddMessage(ctx context.Context, msg *entities.Message) error
}

func (a App) GetHistoryMsg(ctx context.Context) ([]entities.Message, error) {
	return a.repo.GetHistoryMessages(ctx)
}

func (a App) AddMsg(ctx context.Context, msg *entities.Message) error {
	return a.repo.AddMessage(ctx, msg)

}
