package event_consumer

import (
	"context"
	"errors"
	"math"
	"sync"
	"tg_bot/config"
	"tg_bot/events"
	"tg_bot/lib/e"
	"tg_bot/logger"
	"time"
)

type Consumer struct {
	fetcher   events.Fetcher
	processor events.Processor
	cfg       *config.Config
}

func New(fetcher events.Fetcher, processor events.Processor, cfg *config.Config) Consumer {
	return Consumer{
		fetcher:   fetcher,
		processor: processor,
		cfg:       cfg,
	}
}

func (c *Consumer) Start(ctx context.Context) error {
	logger.Log.Debug("Starting consumer")

	errorDelay := c.cfg.Consumer.ErrorInitialDelay
	retries := 0

	for {
		select {
		case <-ctx.Done():
			logger.Log.Info("Consumer stopped by context")
			return ctx.Err()
		case <-time.After(c.cfg.Consumer.PollInterval):
			gotEvents, err := c.fetcher.Fetch(c.cfg.Consumer.BatchSize)
			if err != nil {
				if retries > 5 {
					logger.Log.Errorw("Max retries exceeded", "error", err)
					return e.Wrap("Error fetching events", err)
				}

				delay := calculateBackoff(
					c.cfg.Consumer.ErrorInitialDelay,
					c.cfg.Consumer.ErrorMaxDelay,
					c.cfg.Consumer.ErrorBackoffFactor,
					retries,
				)

				logger.Log.Warnw("Error fetching events",
					"retry", retries,
					"delay", delay,
					"error", err)

				time.Sleep(delay)
				errorDelay = time.Duration(float64(errorDelay) * c.cfg.Consumer.ErrorBackoffFactor)
				retries++
				continue
			}

			retries = 0
			errorDelay = c.cfg.Consumer.ErrorInitialDelay

			if len(gotEvents) == 0 {
				logger.Log.Debug("No events, sleeping", "delay", c.cfg.Consumer.EmptyPollInterval)
				time.Sleep(c.cfg.Consumer.EmptyPollInterval)
				continue
			}

			if err := c.handleEvents(ctx, gotEvents); err != nil {
				logger.Log.Errorw("Error handling events",
					"error", err,
					"event_count", len(gotEvents))

				continue
			}
		}
	}
}

func calculateBackoff(initial, max time.Duration, factor float64, attempt int) time.Duration {
	delay := initial * time.Duration(math.Pow(factor, float64(attempt)))
	if delay > max {
		return max
	}
	return delay
}

func (c *Consumer) handleEvents(ctx context.Context, _events []events.Event) error {
	logger.Log.Debugw("Handling events batch",
		"count", len(_events),
		"worker_count", c.cfg.Consumer.WorkerCount,
		"event_timeout", c.cfg.Consumer.EventProcessTimeout,
		"ack_timeout", c.cfg.Consumer.AckTimeout)

	var (
		wg           sync.WaitGroup
		mu           sync.Mutex
		processedIDs []int
		_errors      []error
		semaphore    = make(chan struct{}, c.cfg.Consumer.WorkerCount)
	)

	for _, event := range _events {
		wg.Add(1)
		semaphore <- struct{}{}

		go func(ev events.Event) {
			defer func() {
				<-semaphore
				wg.Done()
			}()

			eventCtx, cancel := context.WithTimeout(ctx, c.cfg.Consumer.EventProcessTimeout)
			defer cancel()

			eventLog := logger.Log.With(
				"event_id", ev.ID,
				"event_type", ev.Type,
			)

			eventLog.Debug("Processing event")

			if err := c.processor.Process(eventCtx, ev); err != nil {
				eventLog.Warnw("Failed to process event", "error", err)

				mu.Lock()
				_errors = append(_errors, err)
				mu.Unlock()
				return
			}

			eventLog.Debug("Event processed successfully")

			mu.Lock()
			processedIDs = append(processedIDs, ev.ID)
			mu.Unlock()
		}(event)
	}

	wg.Wait()

	logger.Log.Infow("Events processing completed",
		"total", len(_events),
		"processed", len(processedIDs),
		"errors", len(_errors))

	if len(processedIDs) > 0 {
		logger.Log.Debugw("Acknowledging processed events",
			"count", len(processedIDs),
			"first_id", processedIDs[0],
			"last_id", processedIDs[len(processedIDs)-1])

		ackCtx, ackCancel := context.WithTimeout(ctx, c.cfg.Consumer.AckTimeout)
		defer ackCancel()

		if err := c.fetcher.Ack(ackCtx, processedIDs); err != nil {
			logger.Log.Errorw("Failed to acknowledge events",
				"error", err,
				"processed_ids", processedIDs)
			return e.Wrap("can't acknowledge events", err)
		}

		logger.Log.Infow("Events acknowledged",
			"count", len(processedIDs))
	}

	if len(_errors) > 0 {
		var combinedErr error
		for _, err := range _errors {
			if combinedErr == nil {
				combinedErr = err
			} else {
				combinedErr = errors.Join(combinedErr, err)
			}
		}
		return e.Wrap("errors during event processing", combinedErr)
	}

	return nil
}
