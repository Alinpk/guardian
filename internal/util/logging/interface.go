// internal/util/logging/interface.go
package logging

import (
	"time"
	"log/slog"
)

// Logger 主日志接口
type Logger interface {
	Debug(msg string, args ...interface{})
	Info(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	
	With(args ...interface{}) Logger
	
	SetLevel(level Level)
	GetLevel() Level
}

// AuditLogger 审计日志接口
type AuditLogger interface {
	LogOperation(record AuditRecord) error
	Query(criteria AuditQuery) ([]AuditRecord, error)
}

// LogManager 日志管理器接口
type LogManager interface {
	GetLogger(name string) Logger
	CreateLogger(config LoggerConfig) (Logger, error)
	SetGlobalLevel(level Level)
	Close() error
}

// OutputWriter 输出写入器接口
type OutputWriter interface {
	Write(entry slog.Record) error
	Sync() error
	Close() error
	Rotate() error
	GetStats() OutputStats
}

// OutputStats 输出统计
type OutputStats struct {
	WriteCount    int64         `json:"write_count"`
	ErrorCount    int64         `json:"error_count"`
	LastWriteTime time.Time     `json:"last_write_time"`
	BytesWritten  int64         `json:"bytes_written"`
}