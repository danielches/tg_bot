package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	"tg_bot/config"
	"tg_bot/lib/e"
	"tg_bot/logger"
	"tg_bot/storage"
	"time"
)

type Storage struct {
	db           *sql.DB
	queryTimeout time.Duration
}

func New(
	cfg *config.Config) (*Storage, error) {
	logger.Log.Debugw("Opening SQLite database",
		"path", cfg.Storage.SQLitePath,
		"maxOpenConns", cfg.Storage.MaxOpenConns,
		"maxIdleConns", cfg.Storage.MaxIdleConns,
		"connLifetime", cfg.Storage.ConnectionLifetime,
		"queryTimeout", cfg.Storage.QueryTimeout)

	db, err := sql.Open("sqlite3", cfg.Storage.SQLitePath)
	if err != nil {
		return nil, e.Wrap("can't open db", err)
	}

	db.SetMaxOpenConns(cfg.Storage.MaxOpenConns)
	db.SetMaxIdleConns(cfg.Storage.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.Storage.ConnectionLifetime)

	if err = db.Ping(); err != nil {
		return nil, e.Wrap("can't connect to db", err)
	}

	logger.Log.Info("Connected to SQLite database")
	return &Storage{
		db:           db,
		queryTimeout: cfg.Storage.QueryTimeout,
	}, nil
}

func (s *Storage) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if s.queryTimeout > 0 {
		return context.WithTimeout(ctx, s.queryTimeout)
	}
	return context.WithCancel(ctx)
}

func (s *Storage) Save(ctx context.Context, p *storage.Page) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	logger.Log.Debugw("Saving page",
		"url", p.URL,
		"username", p.Username,
		"chat_id", p.ChatID)

	exists, err := s.IsExists(ctx, p)
	if err != nil {
		return e.Wrap("can`t check exists", err)
	}

	if exists {
		return storage.ErrPageAlreadyExists
	}

	q := `INSERT INTO pages (url, username, chat_id) VALUES (?, ?, ?);`

	_, err = s.db.ExecContext(ctx, q, p.URL, p.Username, p.ChatID)
	if err != nil {
		return e.Wrap("can`t save page", err)
	}
	return nil
}

func (s *Storage) PickRandom(ctx context.Context, username string, chatID int) (*storage.Page, error) {
	logger.Log.Debugw("Pick random page", "username", username, "chatID", chatID)

	q := `SELECT url FROM pages
           WHERE username = ? AND chat_id = ?
           ORDER BY random() 
           LIMIT 1;`

	var url string

	err := s.db.QueryRowContext(ctx, q, username, chatID).Scan(&url)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, storage.ErrNoSavedPages
	}
	if err != nil {
		return nil, e.Wrap("can`t get page", err)
	}

	return &storage.Page{
		URL:      url,
		Username: username,
		ChatID:   chatID,
	}, nil
}

func (s *Storage) Remove(ctx context.Context, page *storage.Page) error {
	logger.Log.Debugw("Removing page", "url", page.URL, "user", page.Username)

	q := `DELETE FROM pages WHERE url = ? AND username = ?;`
	_, err := s.db.ExecContext(ctx, q, page.URL, page.Username)
	if err != nil {
		return e.Wrap("can`t remove page", err)
	}
	return nil
}

func (s *Storage) IsExists(ctx context.Context, page *storage.Page) (bool, error) {
	logger.Log.Debugw("Check is exists page", "url", page.URL, "user", page.Username)

	q := `SELECT COUNT(*) FROM pages 
    	WHERE url = ? AND username = ? AND chat_id = ? ;`

	var count int

	err := s.db.QueryRowContext(ctx, q, page.URL, page.Username, page.ChatID).Scan(&count)
	if err != nil {
		return false, e.Wrap("can`t check if page exists", err)
	}

	return count > 0, nil
}

func (s *Storage) Init(ctx context.Context) error {
	logger.Log.Debugw("Initialize tables")

	if err := s.createPagesTable(ctx); err != nil {
		return err
	}

	if err := s.createOffsetsTable(ctx); err != nil {
		return err
	}

	return nil
}

func (s *Storage) createPagesTable(ctx context.Context) error {
	logger.Log.Debugw("Creating pages table")

	q := `CREATE TABLE IF NOT EXISTS pages (
		url TEXT NOT NULL,
		username TEXT NOT NULL,
		chat_id TEXT NOT NULL,
		PRIMARY KEY (url, username, chat_id)
	);`

	_, err := s.db.ExecContext(ctx, q)
	if err != nil {
		return e.Wrap("can't create pages table", err)
	}
	return nil
}

func (s *Storage) createOffsetsTable(ctx context.Context) error {
	logger.Log.Debugw("Creating offsets table")

	q := `CREATE TABLE IF NOT EXISTS offsets (
		consumer_name TEXT PRIMARY KEY,
		offset_value INTEGER NOT NULL DEFAULT 0
	);`

	_, err := s.db.ExecContext(ctx, q)
	if err != nil {
		return e.Wrap("can't create offsets table", err)
	}
	return nil
}

func (s *Storage) GetOffset(ctx context.Context, consumerName string) (int, error) {
	logger.Log.Debugw("Getting offset", "consumerName", consumerName)

	q := `SELECT offset_value FROM offsets WHERE consumer_name = ?;`

	var offset int
	err := s.db.QueryRowContext(ctx, q, consumerName).Scan(&offset)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		if err := s.SaveOffset(ctx, consumerName, 0); err != nil {
			return 0, e.Wrap("can`t create initial offset", err)
		}
		return 0, nil
	case err != nil:
		return 0, e.Wrap(fmt.Sprintf("can't get offset for consumer %s", consumerName), err)
	default:
		return offset, nil
	}
}

func (s *Storage) SaveOffset(ctx context.Context, consumerName string, offset int) error {
	logger.Log.Debugw("Saving offset", "consumerName", consumerName, "offset", offset)

	q := `INSERT INTO offsets (consumer_name, offset_value)
		  VALUES (?, ?)
		  ON CONFLICT(consumer_name) DO UPDATE SET offset_value = excluded.offset_value;`

	_, err := s.db.ExecContext(ctx, q, consumerName, offset)
	if err != nil {
		return e.Wrap(fmt.Sprintf("can't save offset for consumer %s", consumerName), err)
	}
	return nil
}

func (s *Storage) RemoveAllForChat(ctx context.Context, chatID int) error {
	logger.Log.Debugw("Removing all for chat", "chatID", chatID)

	q := `DELETE FROM pages WHERE chat_id = ?`
	_, err := s.db.ExecContext(ctx, q, chatID)
	if err != nil {
		return e.Wrap("can't clear chat data", err)
	}
	return nil
}

func (s *Storage) RemoveAllForUserInChat(ctx context.Context, username string, chatID int) error {
	logger.Log.Debugw("Removing all for user", "username", username, "chatID", chatID)

	q := `DELETE FROM pages WHERE username = ? AND chat_id = ?`
	_, err := s.db.ExecContext(ctx, q, username, chatID)
	if err != nil {
		return e.Wrap("can't clear user data in chat", err)
	}
	return nil
}
