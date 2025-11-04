// internal/util/logging/types.go
package logging

import (
	"log/slog"
	"time"
)

// Level 包装 slog.Level
type Level = slog.Level

const (
	LevelDebug = slog.LevelDebug
	LevelInfo  = slog.LevelInfo
	LevelWarn  = slog.LevelWarn
	LevelError = slog.LevelError
)

// LoggerConfig 配置
type LoggerConfig struct {
	Name         string        `yaml:"name"`
	Level        Level         `yaml:"level"`
	Format       string        `yaml:"format"` // "text", "json", "console"
	OutputPath   string        `yaml:"output_path"`
	EnableCaller bool          `yaml:"enable_caller"`
	
	// Lumberjack 配置
	MaxSize      int           `yaml:"max_size"`      // MB
	MaxAge       int           `yaml:"max_age"`       // 天
	MaxBackups   int           `yaml:"max_backups"`
	Compress     bool          `yaml:"compress"`
	LocalTime    bool          `yaml:"local_time"`
}

// OutputConfig 输出配置
type OutputConfig struct {
	Type    string                 `yaml:"type"`    // "file", "console", "syslog"
	Config  map[string]interface{} `yaml:"config"`
	Enabled bool                   `yaml:"enabled"`
}

// AuditRecord 审计记录
type AuditRecord struct {
	Timestamp time.Time              `json:"timestamp"`
	Operator  string                 `json:"operator"`
	Action    string                 `json:"action"`
	Target    string                 `json:"target"`
	Result    string                 `json:"result"`
	Details   map[string]interface{} `json:"details"`
	IP        string                 `json:"ip,omitempty"`
	UserAgent string                 `json:"user_agent,omitempty"`
}

// AuditQuery 审计查询条件
type AuditQuery struct {
	Operator string    `json:"operator"`
	Action   string    `json:"action"`
	Target   string    `json:"target"`
	From     time.Time `json:"from"`
	To       time.Time `json:"to"`
	Limit    int       `json:"limit"`
}