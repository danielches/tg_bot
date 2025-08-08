package events

import "context"

type Fetcher interface {
	Fetch(limit int) ([]Event, error)
	Ack(ctx context.Context, processedIDs []int) error
}

type Processor interface {
	Process(ctx context.Context, e Event) error
}

type Type int

const (
	Unknown Type = iota
	Message
	BotAdded
	BotRemoved
	UserAdded
	UserRemoved
)

type Event struct {
	Type Type
	Text string
	ID   int
	Meta interface{}
}
