package app

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Web    WebConfig    `toml:"web"`
	Helper HelperConfig `toml:"helper"`
	Log    LogConfig    `toml:"log"`
	DB     DBConfig     `toml:"db"`
	MMDVM  MMDVMConfig  `toml:"mmdvm"`
}

type WebConfig struct {
	Bind string `toml:"bind"`
}

type HelperConfig struct {
	Socket string `toml:"socket"`
}

type LogConfig struct {
	Level string `toml:"level"`
}

// DBConfig points at the SQLite file. Split out from the module-level
// defaults so a Windows dev can override to something inside %TEMP% without
// editing code. An empty Path disables persistence (and therefore disables
// the log pipeline too, since there is nothing to write call rows into).
type DBConfig struct {
	Path string `toml:"path"`
}

// MMDVMConfig knobs the log watcher. Defaults point at the Raspberry Pi
// production locations; on Windows a developer can point LogDir at a temp
// directory to smoke-test the pipeline.
type MMDVMConfig struct {
	Enabled    bool   `toml:"enabled"`
	LogDir     string `toml:"log_dir"`
	LogPattern string `toml:"log_pattern"`
}

func defaultConfig() Config {
	return Config{
		Web:    WebConfig{Bind: "127.0.0.1:8080"},
		Helper: HelperConfig{Socket: "/run/sparq/helper.sock"},
		Log:    LogConfig{Level: "info"},
		DB:     DBConfig{Path: "/var/lib/sparq/sparq.db"},
		MMDVM: MMDVMConfig{
			Enabled:    true,
			LogDir:     "/var/log/pi-star",
			LogPattern: "MMDVM-2006-01-02.log",
		},
	}
}

// LoadConfig reads the TOML file at path. A missing file is not an error —
// defaults apply. Any other read/parse failure is returned as-is so main
// can decide to abort.
func LoadConfig(path string) (Config, error) {
	cfg := defaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("read %s: %w", path, err)
	}

	if err := toml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse %s: %w", path, err)
	}

	if cfg.Web.Bind == "" {
		cfg.Web.Bind = "127.0.0.1:8080"
	}
	if cfg.Helper.Socket == "" {
		cfg.Helper.Socket = "/run/sparq/helper.sock"
	}
	if cfg.Log.Level == "" {
		cfg.Log.Level = "info"
	}
	if cfg.DB.Path == "" {
		cfg.DB.Path = "/var/lib/sparq/sparq.db"
	}
	if cfg.MMDVM.LogDir == "" {
		cfg.MMDVM.LogDir = "/var/log/pi-star"
	}
	if cfg.MMDVM.LogPattern == "" {
		cfg.MMDVM.LogPattern = "MMDVM-2006-01-02.log"
	}
	return cfg, nil
}

func (c Config) SlogLevel() slog.Level {
	switch strings.ToLower(c.Log.Level) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
