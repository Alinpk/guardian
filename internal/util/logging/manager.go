// internal/util/logging/manager.go
package logging

import (
	"fmt"
	"sync"
)

// logManager 日志管理器实现
type logManager struct {
	loggers map[string]Logger
	config  LoggerConfig
	mu      sync.RWMutex
}

// NewLogManager 创建新的日志管理器
func NewLogManager() LogManager {
	return &logManager{
		loggers: make(map[string]Logger),
		config: LoggerConfig{
			Level:  LevelInfo,
			Format: "text",
		},
	}
}

func (m *logManager) GetLogger(name string) Logger {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if logger, exists := m.loggers[name]; exists {
		return logger
	}

	// 创建默认日志器
	config := m.config
	config.Name = name
	logger := newSlogLogger(name, config)
	m.loggers[name] = logger
	
	return logger
}

func (m *logManager) CreateLogger(config LoggerConfig) (Logger, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.loggers[config.Name]; exists {
		return nil, fmt.Errorf("logger %s already exists", config.Name)
	}

	logger := newSlogLogger(config.Name, config)
	m.loggers[config.Name] = logger
	return logger, nil
}

func (m *logManager) SetGlobalLevel(level Level) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.config.Level = level
	for _, logger := range m.loggers {
		logger.SetLevel(level)
	}
}

func (m *logManager) Close() error {
	// slog 和 lumberjack 会自动处理资源清理
	return nil
}	