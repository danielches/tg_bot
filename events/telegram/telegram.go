package telegram

import (
	"context"
	"errors"
	"sync"
	"tg_bot/clients/telegram"
	"tg_bot/events"
	"tg_bot/lib/e"
	"tg_bot/logger"
	"tg_bot/storage"
)

const (
	consumerName = "telegram"
	StatusKicked = "kicked"
	StatusLeft   = "left"
	StatusMember = "member"
)

type Processor struct {
	tg         *telegram.Client
	storage    storage.Storage
	mu         sync.Mutex
	pendingAck map[int]bool
}

type Meta struct {
	ChatID   int
	Username string
}

var (
	ErrUnknownEventType = errors.New("unknown event type")
	ErrUnknownMetaType  = errors.New("unknown meta type")
)

func New(client *telegram.Client, storage storage.Storage) *Processor {
	return &Processor{
		tg:         client,
		storage:    storage,
		pendingAck: make(map[int]bool),
	}
}

func (p *Processor) Fetch(limit int) ([]events.Event, error) {
	offset, err := p.storage.GetOffset(context.Background(), consumerName)
	if err != nil {
		logger.Log.Errorw("can't get offset", err)
		offset = 0
	}

	updates, err := p.tg.Updates(offset, limit)
	if err != nil {
		return nil, e.Wrap("can`t get events", err)
	}

	if len(updates) == 0 {
		return nil, nil
	}

	res := make([]events.Event, 0, len(updates))
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, u := range updates {
		event := event(u)
		res = append(res, event)
		p.pendingAck[event.ID] = true
	}
	return res, nil
}

func (p *Processor) Ack(ctx context.Context, processedIDs []int) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, id := range processedIDs {
		delete(p.pendingAck, id)
	}

	minPending := -1
	for id := range p.pendingAck {
		if minPending == -1 || id < minPending {
			minPending = id
		}
	}

	if minPending == -1 && len(processedIDs) > 0 {
		maxID := 0
		for _, id := range processedIDs {
			if maxID < id {
				maxID = id
			}
		}
		minPending = maxID + 1
	}

	if minPending != -1 {
		if err := p.storage.SaveOffset(ctx, consumerName, minPending); err != nil {
			return e.Wrap("can`t save offset", err)
		}
	}

	return nil
}

func (p *Processor) Process(ctx context.Context, event events.Event) error {

	logger.Log.Debugw("Processing event",
		"type", event.Type,
		"id", event.ID,
		"text", event.Text)

	switch event.Type {
	case events.Message:
		return p.processMessage(ctx, event)
	case events.BotAdded:
		return p.processBotAdded(ctx, event)
	case events.BotRemoved:
		return p.processBotRemoved(ctx, event)
	case events.UserAdded:
		return p.processUserAdded(ctx, event)
	case events.UserRemoved:
		return p.processUserRemoved(ctx, event)
	default:
		return e.Wrap("unknown event type", ErrUnknownEventType)
	}
}

func (p *Processor) processMessage(ctx context.Context, event events.Event) error {
	if event.Text == "" {
		return nil
	}

	meta, err := meta(event)
	if err != nil {
		return e.Wrap("can't process message", err)
	}

	return p.doCmd(ctx, event.Text, meta.ChatID, meta.Username)
}

func (p *Processor) processBotAdded(ctx context.Context, event events.Event) error {
	meta, err := meta(event)
	if err != nil {
		return err
	}

	logger.Log.Infow("Bot added to chat", "meta.ChatID", meta.ChatID, "meta.Username", meta.Username)
	return nil
}

func (p *Processor) processBotRemoved(ctx context.Context, event events.Event) error {
	meta, err := meta(event)
	if err != nil {
		return err
	}
	logger.Log.Infow("Bot removed from chat", "meta.ChatID", meta.ChatID, "meta.Username", meta.Username)
	return p.storage.RemoveAllForChat(ctx, meta.ChatID)
}

func (p *Processor) processUserAdded(ctx context.Context, event events.Event) error {
	meta, err := meta(event)
	if err != nil {
		return err
	}
	logger.Log.Infow("User", "meta.Username", meta.Username, "added to chat", "meta.ChatID", meta.ChatID)
	return nil
}

func (p *Processor) processUserRemoved(ctx context.Context, event events.Event) error {
	meta, err := meta(event)
	if err != nil {
		return err
	}
	logger.Log.Infow("User removed", "meta.Username", meta.Username, "meta.ChatID", meta.ChatID)
	return p.storage.RemoveAllForUserInChat(ctx, meta.Username, meta.ChatID)
}

func meta(event events.Event) (Meta, error) {
	res, ok := event.Meta.(Meta)
	if !ok {
		return Meta{}, e.Wrap("can`t get meta", ErrUnknownMetaType)
	}
	return res, nil
}

func event(upd telegram.Update) events.Event {
	if upd.MyChatMember != nil {
		return botStatusEvent(upd)
	}
	if upd.ChatMember != nil {
		return userStatusEvent(upd)
	}
	if upd.Message != nil {
		return messageEvent(upd)
	}
	return events.Event{Type: events.Unknown}
}

func messageEvent(upd telegram.Update) events.Event {
	return events.Event{
		Type: events.Message,
		ID:   upd.ID,
		Text: fetchText(upd),
		Meta: Meta{
			ChatID:   upd.Message.Chat.ID,
			Username: upd.Message.From.Username,
		},
	}
}

func botStatusEvent(upd telegram.Update) events.Event {
	status := upd.MyChatMember.NewChatMember.Status
	eventType := events.Unknown

	switch status {
	case StatusMember, "administrator", "creator", "restricted":
		eventType = events.BotAdded
	case StatusKicked, StatusLeft:
		eventType = events.BotRemoved
	}

	return events.Event{
		Type: eventType,
		ID:   upd.ID,
		Meta: Meta{
			ChatID:   upd.MyChatMember.Chat.ID,
			Username: upd.MyChatMember.From.Username,
		},
	}
}
func userStatusEvent(upd telegram.Update) events.Event {
	status := upd.ChatMember.NewChatMember.Status
	eventType := events.Unknown

	switch status {
	case StatusMember, "administrator", "creator":
		eventType = events.UserAdded
	case StatusKicked, StatusLeft:
		eventType = events.UserRemoved
	}

	return events.Event{
		Type: eventType,
		ID:   upd.ID,
		Meta: Meta{
			ChatID:   upd.ChatMember.Chat.ID,
			Username: upd.ChatMember.NewChatMember.User.Username,
		},
	}
}

func fetchText(upd telegram.Update) string {
	if upd.Message == nil {
		return ""
	}
	return upd.Message.Text
}
