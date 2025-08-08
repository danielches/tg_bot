package telegram

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"tg_bot/lib/e"
	"tg_bot/logger"
	"tg_bot/storage"
)

const (
	RndCmd   = "/rnd"
	HelpCmd  = "/help"
	StartCmd = "/start"
)

func (p *Processor) doCmd(ctx context.Context, text string, chatID int, username string) error {
	text = strings.TrimSpace(text)

	logger.Log.Infow("Executing command",
		"text", text,
		"chat_id", chatID,
		"username", username)

	if isAddCmd(text) {
		return p.savePage(ctx, chatID, text, username)
	}

	switch text {
	case RndCmd:
		return p.sendRandom(ctx, chatID, username)
	case HelpCmd:
		return p.sendHelp(chatID)
	case StartCmd:
		return p.sendHello(chatID)
	default:
		return p.tg.SendMessage(chatID, msgUnknownCommand)
	}
}

func (p *Processor) savePage(ctx context.Context, chatID int, pageURL string, username string) (err error) {
	defer func() { err = e.WrapIfErr("can`t do command: save page", err) }()

	logger.Log.Infow("Saving page",
		"url", pageURL,
		"chat_id", chatID,
		"username", username)

	page := &storage.Page{
		URL:      pageURL,
		Username: username,
		ChatID:   chatID,
	}

	if err := p.storage.Save(ctx, page); err != nil {
		if errors.Is(err, storage.ErrPageAlreadyExists) {
			return p.tg.SendMessage(chatID, msgAlreadyExists)
		}
	}

	if err := p.tg.SendMessage(chatID, msgSaved); err != nil {
		return err
	}

	return nil
}

func (p *Processor) sendRandom(ctx context.Context, chatID int, username string) (err error) {
	defer func() { err = e.WrapIfErr("can`t do command: send random", err) }()

	page, err := p.storage.PickRandom(ctx, username, chatID)
	if err != nil && !errors.Is(err, storage.ErrNoSavedPages) {
		return err
	}
	if errors.Is(err, storage.ErrNoSavedPages) {
		return p.tg.SendMessage(chatID, msgNoSavedPages)
	}

	if err := p.tg.SendMessage(chatID, page.URL); err != nil {
		return err
	}

	return p.storage.Remove(ctx, page)
}

func (p *Processor) sendHelp(chatID int) (err error) {
	return p.tg.SendMessage(chatID, msgHelp)
}

func (p *Processor) sendHello(chatID int) (err error) {
	return p.tg.SendMessage(chatID, msgHello)
}

func isAddCmd(text string) bool {
	return isURL(text)
}

func isURL(text string) bool {
	u, err := url.Parse(text)

	return err == nil && u.Scheme != "" && u.Host != ""
}
