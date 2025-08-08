package config

import (
	"fmt"
	"github.com/spf13/viper"
	"sync"
	"time"
)

type Config struct {
	Telegram struct {
		Host             string        `mapstructure:"host"`
		Token            string        `mapstructure:"token"`
		RequestTimeout   time.Duration `mapstructure:"request_timeout"`
		UpdatesTimeout   time.Duration `mapstructure:"updates_timeout"`
		MaxRetries       int           `mapstructure:"max_retries"`
		RetryDelayBase   time.Duration `mapstructure:"retry_delay_base"`
		RetryDelayFactor float64       `mapstructure:"retry_delay_factor"`
	} `mapstructure:"telegram"`

	Storage struct {
		SQLitePath         string        `mapstructure:"sqlite_path"`
		InitTimeout        time.Duration `mapstructure:"init_timeout"`
		QueryTimeout       time.Duration `mapstructure:"query_timeout"`
		ConnectionLifetime time.Duration `mapstructure:"connection_lifetime"`
		MaxOpenConns       int           `mapstructure:"max_open_conns"`
		MaxIdleConns       int           `mapstructure:"max_idle_conns"`
	} `mapstructure:"storage"`

	Consumer struct {
		BatchSize           int           `mapstructure:"batch_size"`
		WorkerCount         int           `mapstructure:"worker_count"`
		PollInterval        time.Duration `mapstructure:"poll_interval"`
		EmptyPollInterval   time.Duration `mapstructure:"empty_poll_interval"`
		ErrorInitialDelay   time.Duration `mapstructure:"error_initial_delay"`
		ErrorMaxDelay       time.Duration `mapstructure:"error_max_delay"`
		ErrorBackoffFactor  float64       `mapstructure:"error_backoff_factor"`
		EventProcessTimeout time.Duration `mapstructure:"event_process_timeout"`
		AckTimeout          time.Duration `mapstructure:"ack_timeout"`
	} `mapstructure:"consumer"`

	Server struct {
		ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`
	} `mapstructure:"server"`

	Logger struct {
		Level string `mapstructure:"level"`
	} `mapstructure:"logger"`
}

var (
	once   sync.Once
	config *Config
)

func Load(path string) (*Config, error) {
	var err error
	once.Do(func() {
		viper.SetConfigFile(path)
		viper.AutomaticEnv()

		if err := viper.ReadInConfig(); err != nil {
			if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
				return
			}
			err = nil
		}

		config = &Config{}
		err = viper.Unmarshal(config)
	})

	if config == nil {
		return nil, fmt.Errorf("config not initialiazed: %s", path)
	}

	return config, err
}
