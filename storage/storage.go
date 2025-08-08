package storage

import (
	"context"
	"errors"
)

type Storage interface {
	Save(ctx context.Context, p *Page) error
	PickRandom(ctx context.Context, username string, chatID int) (*Page, error)
	Remove(ctx context.Context, p *Page) error
	IsExists(ctx context.Context, p *Page) (bool, error)
	RemoveAllForChat(ctx context.Context, chatID int) error
	RemoveAllForUserInChat(ctx context.Context, username string, chatID int) error
	GetOffset(ctx context.Context, consumerName string) (int, error)
	SaveOffset(ctx context.Context, consumerName string, offset int) error
}

var (
	ErrNoSavedPages      = errors.New("no saved page")
	ErrPageAlreadyExists = errors.New("page already exists")
)

type Page struct {
	URL      string
	Username string
	ChatID   int
}
