// internal/util/logging/slog_logger.go
package logging

import (
	"log/slog"
	"os"
	"sync"
	
	"gopkg.in/natefinch/lumberjack.v2"
)

// slogLogger 基于 slog 的日志器实现
type slogLogger struct {
	*slog.Logger
	name  string
	level Level
	mu    sync.RWMutex
}

// newSlogLogger 创建新的 slog 日志器
func newSlogLogger(name string, config LoggerConfig) *slogLogger {
	handler := createHandler(config)
	
	return &slogLogger{
		Logger: slog.New(handler),
		name:   name,
		level:  config.Level,
	}
}

// createHandler 创建日志处理器
func createHandler(config LoggerConfig) slog.Handler {
	// 创建输出
	var output *lumberjack.Logger
	if config.OutputPath != "" {
		output = &lumberjack.Logger{
			Filename:   config.OutputPath,
			MaxSize:    config.MaxSize,
			MaxAge:     config.MaxAge,
			MaxBackups: config.MaxBackups,
			Compress:   config.Compress,
			LocalTime:  config.LocalTime,
		}
	}

	// 创建 handler 选项
	opts := &slog.HandlerOptions{
		Level:     config.Level,
		AddSource: config.EnableCaller,
	}

	// 根据格式创建不同的 handler
	var handler slog.Handler
	if config.Format == "json" {
		if output != nil {
			handler = slog.NewJSONHandler(output, opts)
		} else {
			handler = slog.NewJSONHandler(os.Stdout, opts)
		}
	} else {
		if output != nil {
			handler = slog.NewTextHandler(output, opts)
		} else {
			handler = slog.NewTextHandler(os.Stdout, opts)
		}
	}

	return handler
}

func (l *slogLogger) Debug(msg string, args ...interface{}) {
	l.Logger.Debug(msg, args...)
}

func (l *slogLogger) Info(msg string, args ...interface{}) {
	l.Logger.Info(msg, args...)
}

func (l *slogLogger) Warn(msg string, args ...interface{}) {
	l.Logger.Warn(msg, args...)
}

func (l *slogLogger) Error(msg string, args ...interface{}) {
	l.Logger.Error(msg, args...)
}

func (l *slogLogger) With(args ...interface{}) Logger {
	return &slogLogger{
		Logger: l.Logger.With(args...),
		name:   l.name,
		level:  l.level,
	}
}

func (l *slogLogger) SetLevel(level Level) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = level
}

func (l *slogLogger) GetLevel() Level {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.level
}