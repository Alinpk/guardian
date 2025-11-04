// internal/util/logging/logger_test.go
package logging

import (
	"context"
	"log/slog"
	"testing"
	"time"
)

func TestSlogLogger_BasicLogging(t *testing.T) {
	logger, handler := TestLogger(LevelDebug)

	logger.Info("test message", "key", "value")
	logger.Error("error message", "error", "something went wrong")

	records := handler.GetRecords()
	if len(records) != 2 {
		t.Fatalf("Expected 2 records, got %d", len(records))
	}

	if records[0].Message != "test message" {
		t.Errorf("Expected 'test message', got '%s'", records[0].Message)
	}

	if records[1].Message != "error message" {
		t.Errorf("Expected 'error message', got '%s'", records[1].Message)
	}
}

func TestSlogLogger_LevelFiltering(t *testing.T) {
	logger, handler := TestLogger(LevelWarn)

	// 这些日志应该被过滤掉
	logger.Debug("debug message")
	logger.Info("info message")

	// 这些日志应该被记录
	logger.Warn("warn message")
	logger.Error("error message")

	debugCount := handler.CountByLevel(LevelDebug)
	infoCount := handler.CountByLevel(LevelInfo)
	warnCount := handler.CountByLevel(LevelWarn)
	errorCount := handler.CountByLevel(LevelError)

	if debugCount != 0 {
		t.Error("DEBUG messages should be filtered at WARN level")
	}
	if infoCount != 0 {
		t.Error("INFO messages should be filtered at WARN level")
	}
	if warnCount != 1 {
		t.Error("WARN messages should be recorded")
	}
	if errorCount != 1 {
		t.Error("ERROR messages should be recorded")
	}
}

func TestSlogLogger_WithFields(t *testing.T) {
	logger, handler := TestLogger(LevelDebug)

	// 创建带字段的日志器
	childLogger := logger.With("service", "api", "version", 1)
	childLogger.Info("service started", "port", 8080)

	record := handler.GetLastRecord()
	if record == nil {
		t.Fatal("No log record found")
	}

	// 检查字段
	hasService := false
	hasVersion := false
	hasPort := false

	record.Attrs(func(attr slog.Attr) bool {
		switch attr.Key {
		case "service":
			if attr.Value.String() == "api" {
				hasService = true
			}
		case "version":
			if attr.Value.Int64() == 1 {
				hasVersion = true
			}
		case "port":
			if attr.Value.Int64() == 8080 {
				hasPort = true
			}
		}
		return true
	})

	if !hasService {
		t.Error("Missing service field")
	}
	if !hasVersion {
		t.Error("Missing version field")
	}
	if !hasPort {
		t.Error("Missing port field")
	}
}

func TestLogManager_CreateAndGetLogger(t *testing.T) {
	manager := NewLogManager()

	// 创建自定义日志器
	config := LoggerConfig{
		Name:   "custom",
		Level:  LevelDebug,
		Format: "json",
	}

	_, err := manager.CreateLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	// 获取同一个日志器
	retrievedLogger := manager.GetLogger("custom")
	if retrievedLogger == nil {
		t.Error("GetLogger should return logger instance")
	}

	// 测试默认日志器
	defaultLogger := manager.GetLogger("default")
	if defaultLogger == nil {
		t.Error("GetLogger should create default logger if not exists")
	}
}

func TestLogManager_GlobalLevel(t *testing.T) {
	manager := NewLogManager()

	// 创建两个日志器
	logger1 := manager.GetLogger("logger1")
	logger2 := manager.GetLogger("logger2")

	// 设置全局级别
	manager.SetGlobalLevel(LevelError)

	if logger1.GetLevel() != LevelError {
		t.Error("Logger1 level should be ERROR after global level change")
	}

	if logger2.GetLevel() != LevelError {
		t.Error("Logger2 level should be ERROR after global level change")
	}
}

func TestAuditLogger_Basic(t *testing.T) {
	auditLogger := TestAuditLogger()

	record := AuditRecord{
		Timestamp: time.Now(),
		Operator:  "admin",
		Action:    "config_update",
		Target:    "process.policies",
		Result:    "success",
		Details: map[string]interface{}{
			"changes": 3,
			"reason":  "performance_optimization",
		},
	}

	err := auditLogger.LogOperation(record)
	if err != nil {
		t.Fatalf("Failed to log audit: %v", err)
	}

	records := auditLogger.GetRecords()
	if len(records) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(records))
	}

	if records[0].Operator != "admin" {
		t.Errorf("Expected operator 'admin', got '%s'", records[0].Operator)
	}

	if records[0].Action != "config_update" {
		t.Errorf("Expected action 'config_update', got '%s'", records[0].Action)
	}
}

func TestAuditLogger_Query(t *testing.T) {
	auditLogger := TestAuditLogger()

	// 添加测试数据
	records := []AuditRecord{
		{
			Timestamp: time.Now().Add(-2 * time.Hour),
			Operator:  "admin",
			Action:    "process_restart",
			Target:    "api-server",
			Result:    "success",
		},
		{
			Timestamp: time.Now().Add(-1 * time.Hour),
			Operator:  "system",
			Action:    "policy_execution",
			Target:    "high_cpu_policy",
			Result:    "triggered",
		},
		{
			Timestamp: time.Now(),
			Operator:  "admin",
			Action:    "config_update",
			Target:    "monitor_settings",
			Result:    "success",
		},
	}

	for _, record := range records {
		auditLogger.LogOperation(record)
	}

	// 测试查询
	query := AuditQuery{
		Operator: "admin",
		Limit:    10,
	}

	results, err := auditLogger.Query(query)
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results for operator 'admin', got %d", len(results))
	}

	for _, result := range results {
		if result.Operator != "admin" {
			t.Errorf("Expected operator 'admin', got '%s'", result.Operator)
		}
	}
}

func TestFactoryFunctions(t *testing.T) {
	// 测试默认日志器
	defaultLogger := NewDefaultLogger()
	if defaultLogger == nil {
		t.Error("NewDefaultLogger should return a logger")
	}

	// 测试进程日志器
	processLogger := NewProcessLogger()
	if processLogger == nil {
		t.Error("NewProcessLogger should return a logger")
	}

	// 测试系统日志器
	systemLogger := NewSystemLogger()
	if systemLogger == nil {
		t.Error("NewSystemLogger should return a logger")
	}
}

func TestExtractLogger(t *testing.T) {
	logger, handler := TestLogger(LevelDebug)

	// 创建带上下文的日志器
	ctx := context.WithValue(context.Background(), "request_id", "req-123")
	ctx = context.WithValue(ctx, "user", "admin")

	extractedLogger := ExtractLogger(ctx, logger)
	extractedLogger.Info("request processed")

	record := handler.GetLastRecord()
	if record == nil {
		t.Fatal("No log record found")
	}

	hasRequestID := false
	hasUser := false

	record.Attrs(func(attr slog.Attr) bool {
		switch attr.Key {
		case "request_id":
			if attr.Value.String() == "req-123" {
				hasRequestID = true
			}
		case "user":
			if attr.Value.String() == "admin" {
				hasUser = true
			}
		}
		return true
	})

	if !hasRequestID {
		t.Error("Missing request_id field from context")
	}
	if !hasUser {
		t.Error("Missing user field from context")
	}
}

// 基准测试
func BenchmarkLogger_Info(b *testing.B) {
	logger, _ := TestLogger(LevelDebug)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("benchmark message", "iteration", i)
	}
}

func BenchmarkLogger_WithFields(b *testing.B) {
	logger, _ := TestLogger(LevelDebug)
	childLogger := logger.With("service", "api", "env", "test")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		childLogger.Info("benchmark message", "iteration", i)
	}
}

func BenchmarkAuditLogger_LogOperation(b *testing.B) {
	auditLogger := TestAuditLogger()
	record := AuditRecord{
		Operator: "test",
		Action:   "benchmark",
		Target:   "test",
		Result:   "success",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		auditLogger.LogOperation(record)
	}
}
