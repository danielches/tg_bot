package telegram

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"tg_bot/config"
	"tg_bot/lib/e"
	"tg_bot/logger"
	"time"
)

type Client struct {
	host     string
	basePath string
	client   http.Client
	cfg      *config.Config
}

const (
	getUpdatesMethod  = "getUpdates"
	sendMessageMethod = "sendMessage"
)

func New(host string, token string, cfg *config.Config) *Client {
	logger.Log.Debugw("Creating telegram client", "host", host, "+bot_token")
	return &Client{
		host:     host,
		basePath: newBasePath(token),
		client:   http.Client{},
		cfg:      cfg,
	}
}

func newBasePath(token string) string {
	return "bot" + token
}

func (c *Client) Updates(offset int, limit int) ([]Update, error) {
	ctx, cancel := context.WithTimeout(context.Background(), c.cfg.Telegram.UpdatesTimeout)
	defer cancel()

	q := url.Values{}
	q.Add("offset", strconv.Itoa(offset))
	q.Add("limit", strconv.Itoa(limit))
	q.Add("timeout", strconv.Itoa(int(c.cfg.Telegram.UpdatesTimeout.Seconds())))

	return c.doRequestWithRetry(ctx, getUpdatesMethod, q)
}

func (c *Client) doRequestWithRetry(ctx context.Context, method string, query url.Values) ([]Update, error) {
	var lastError error

	for i := 0; i <= c.cfg.Telegram.MaxRetries; i++ {
		if i > 0 {
			delay := calculateDelay(c.cfg.Telegram.RetryDelayBase, c.cfg.Telegram.RetryDelayFactor, i)
			logger.Log.Warnw("Retrying request",
				"method", method,
				"attempt", i,
				"delay", delay,
				"error", lastError)

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}

		data, err := c.doRequest(method, query)
		if err == nil {
			var res UpdatesResponse
			if err := json.Unmarshal(data, &res); err != nil {
				return nil, e.Wrap("can't decode response", err)
			}
			return res.Result, nil
		}

		lastError = err
	}

	return nil, e.Wrap("max retries exceeded", lastError)
}

func (c *Client) Close() {
	c.client.CloseIdleConnections()
	logger.Log.Debug("Telegram client connections closed")
}

func calculateDelay(base time.Duration, factor float64, attempt int) time.Duration {
	delay := base * time.Duration(math.Pow(factor, float64(attempt-1)))
	if delay > 5*time.Minute {
		return 5 * time.Minute
	}
	return delay
}

func (c *Client) SendMessage(chatID int, text string) error {
	q := url.Values{}
	q.Add("chat_id", strconv.Itoa(chatID))
	q.Add("text", text)

	_, err := c.doRequest(sendMessageMethod, q)
	if err != nil {
		return e.Wrap("can`t send message", err)
	}

	return nil
}

func (c *Client) doRequest(method string, query url.Values) (data []byte, err error) {

	defer func() { err = e.WrapIfErr("can`t do request", err) }()

	u := url.URL{
		Scheme: "https",
		Host:   c.host,
		Path:   path.Join(c.basePath, method),
	}

	logger.Log.Debugw("Sending request to Telegram API",
		"method", method,
		"url", u.String(),
		"query", query)

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}

	req.URL.RawQuery = query.Encode()

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			logger.Log.Warnw("Error closing response body", "error", cerr)
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return nil, e.Wrap("unexpected status code: "+resp.Status, nil)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	logger.Log.Debugw("Received response from Telegram API",
		"method", method,
		"status", resp.Status,
		"body_size", len(body))

	return body, nil
}
