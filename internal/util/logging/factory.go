// internal/util/logging/factory.go
package logging

import (
	"context"
	"log/slog"
)

// NewDefaultLogger 快速创建预配置的默认日志器
func NewDefaultLogger() Logger {
	manager := NewLogManager()
	return manager.GetLogger("default")
}

// NewProcessLogger 创建进程监控专用日志器
func NewProcessLogger() Logger {
	manager := NewLogManager()
	config := LoggerConfig{
		Name:       "process",
		Level:      LevelInfo,
		Format:     "json",
		OutputPath: "/var/log/guardian/process.log",
		MaxSize:    100, // MB
		MaxAge:     30,  // days
		MaxBackups: 10,
		Compress:   true,
	}

	logger, _ := manager.CreateLogger(config)
	return logger
}

// NewSystemLogger 创建系统监控专用日志器
func NewSystemLogger() Logger {
	manager := NewLogManager()
	config := LoggerConfig{
		Name:         "system",
		Level:        LevelInfo,
		Format:       "text",
		EnableCaller: true,
	}

	logger, _ := manager.CreateLogger(config)
	return logger
}

// NewAuditLoggerWithConfig 根据配置创建审计日志器
func NewAuditLoggerWithConfig(config LoggerConfig) AuditLogger {
	return NewAuditLogger(config)
}

// ExtractLogger 从上下文提取日志器
func ExtractLogger(ctx context.Context, logger Logger) Logger {
	// 从上下文提取跟踪信息
	if requestID := ctx.Value("request_id"); requestID != nil {
		logger = logger.With("request_id", requestID)
	}
	if user := ctx.Value("user"); user != nil {
		logger = logger.With("user", user)
	}
	return logger
}

// TestLogger 创建测试用的日志器
func TestLogger(level Level) (Logger, *testHandler) {
	handler := newTestHandler(level)
	logger := slog.New(handler)
	return &slogLogger{
		Logger: logger,
		name:   "test",
		level:  level,
	}, handler
}

// TestAuditLogger 创建测试用的审计日志器
func TestAuditLogger() *memoryAuditLogger {
	return newMemoryAuditLogger()
}
