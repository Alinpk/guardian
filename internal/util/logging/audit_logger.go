// internal/util/logging/audit_logger.go
package logging

import (
	"encoding/json"
	"sync"
	"time"
	
	"gopkg.in/natefinch/lumberjack.v2"
)

// fileAuditLogger 文件审计日志器
type fileAuditLogger struct {
	writer *lumberjack.Logger
	mu     sync.Mutex
}

// NewAuditLogger 创建审计日志器
func NewAuditLogger(config LoggerConfig) AuditLogger {
	writer := &lumberjack.Logger{
		Filename:   getAuditLogPath(config),
		MaxSize:    config.MaxSize,
		MaxAge:     config.MaxAge,
		MaxBackups: config.MaxBackups,
		Compress:   config.Compress,
		LocalTime:  config.LocalTime,
	}
	
	return &fileAuditLogger{
		writer: writer,
	}
}

func getAuditLogPath(config LoggerConfig) string {
	if config.OutputPath != "" {
		return config.OutputPath
	}
	return "/var/log/guardian/audit.log"
}

func (a *fileAuditLogger) LogOperation(record AuditRecord) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if record.Timestamp.IsZero() {
		record.Timestamp = time.Now()
	}

	data, err := json.Marshal(record)
	if err != nil {
		return err
	}

	_, err = a.writer.Write(append(data, '\n'))
	return err
}

func (a *fileAuditLogger) Query(criteria AuditQuery) ([]AuditRecord, error) {
	// 简化实现：在实际项目中可能需要数据库支持
	// 这里返回空结果，表示功能占位
	return []AuditRecord{}, nil
}

// memoryAuditLogger 内存审计日志器（用于测试）
type memoryAuditLogger struct {
	records []AuditRecord
	mu      sync.RWMutex
}

func newMemoryAuditLogger() *memoryAuditLogger {
	return &memoryAuditLogger{
		records: make([]AuditRecord, 0),
	}
}

func (m *memoryAuditLogger) LogOperation(record AuditRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if record.Timestamp.IsZero() {
		record.Timestamp = time.Now()
	}
	
	m.records = append(m.records, record)
	return nil
}

func (m *memoryAuditLogger) Query(criteria AuditQuery) ([]AuditRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	var results []AuditRecord
	for _, record := range m.records {
		if matchesCriteria(record, criteria) {
			results = append(results, record)
		}
	}
	
	if criteria.Limit > 0 && len(results) > criteria.Limit {
		results = results[:criteria.Limit]
	}
	
	return results, nil
}

func matchesCriteria(record AuditRecord, criteria AuditQuery) bool {
	if criteria.Operator != "" && record.Operator != criteria.Operator {
		return false
	}
	if criteria.Action != "" && record.Action != criteria.Action {
		return false
	}
	if criteria.Target != "" && record.Target != criteria.Target {
		return false
	}
	if !criteria.From.IsZero() && record.Timestamp.Before(criteria.From) {
		return false
	}
	if !criteria.To.IsZero() && record.Timestamp.After(criteria.To) {
		return false
	}
	return true
}

func (m *memoryAuditLogger) GetRecords() []AuditRecord {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.records
}

func (m *memoryAuditLogger) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.records = make([]AuditRecord, 0)
}