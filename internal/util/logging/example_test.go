// internal/util/logging/example_test.go
package logging

import (
	"context"
	"testing"
	"time"
)

func Example() {
	// 快速开始
	logger := NewDefaultLogger()
	
	// 基础使用
	logger.Info("Guardian 启动", "version", "1.0.0", "pid", 1234)
	
	// 带字段的日志
	processLogger := logger.With("service", "api-server", "port", 8080)
	processLogger.Info("服务启动成功")
	processLogger.Error("健康检查失败", "endpoint", "/health", "timeout", 5*time.Second)
	
	// 审计日志
	auditLogger := NewAuditLogger(LoggerConfig{
		OutputPath: "/var/log/guardian/audit.log",
		MaxSize:    100,
		MaxAge:     365,
	})
	
	auditLogger.LogOperation(AuditRecord{
		Operator: "system",
		Action:   "process_restart", 
		Target:   "service:api-server",
		Result:   "success",
		Details: map[string]interface{}{
			"reason": "high_memory",
			"pid":    1234,
		},
	})
	
	// 上下文日志
	ctx := context.WithValue(context.Background(), "request_id", "req-123")
	ctxLogger := ExtractLogger(ctx, logger)
	ctxLogger.Info("处理请求")
}

func TestExampleUsage(t *testing.T) {
	// 这个测试验证示例代码能够正常编译和运行
	Example()
}