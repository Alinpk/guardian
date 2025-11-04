// internal/util/logging/test_utils.go
package logging

import (
	"context"
	"log/slog"
	"sync"
)

// testHandler 测试用的内存 handler
type testHandler struct {
	records []slog.Record
	mu      sync.Mutex
	level   slog.Level
	attrs   []slog.Attr
	groups  []string
}

func newTestHandler(level slog.Level) *testHandler {
	return &testHandler{
		records: make([]slog.Record, 0),
		level:   level,
	}
}

func (h *testHandler) Dump() []slog.Record {
	h.mu.Lock()
	defer h.mu.Unlock()
	copied := make([]slog.Record, len(h.records))
	copy(copied, h.records)
	return copied
}

func (h *testHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return true
}

func (h *testHandler) Handle(ctx context.Context, r slog.Record) error {
	if r.Level < h.level {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	// 先补静态属性
	allAttrs := make([]slog.Attr, 0, len(h.attrs))
	allAttrs = append(allAttrs, h.attrs...)
	// 后补动态属性
	r.Attrs(func(attr slog.Attr) bool {
		allAttrs = append(allAttrs, attr)
		return true
	})
	// 处理分组
	groupedAttrs := h.applyGroups(allAttrs)
	allAttrs = groupedAttrs

	r.AddAttrs(allAttrs...)
	h.records = append(h.records, r)
	return nil
}

func (h *testHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.attrs = append(h.attrs, attrs...)
	return h
}

func (h *testHandler) WithGroup(name string) slog.Handler {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.groups = append(h.groups, name)
	return h
}

func (h *testHandler) GetRecords() []slog.Record {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.records
}

func (h *testHandler) Clear() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.records = make([]slog.Record, 0)
}

func (h *testHandler) CountByLevel(level slog.Level) int {
	h.mu.Lock()
	defer h.mu.Unlock()

	count := 0
	for _, record := range h.records {
		if record.Level == level {
			count++
		}
	}
	return count
}

func (h *testHandler) GetLastRecord() *slog.Record {
	h.mu.Lock()
	defer h.mu.Unlock()

	if len(h.records) == 0 {
		return nil
	}
	return &h.records[len(h.records)-1]
}

func (h *testHandler) applyGroups(attrs []slog.Attr) []slog.Attr {
	if len(h.groups) == 0 {
		return attrs // 无分组时直接返回
	}
	prefixed := make([]slog.Attr, 0, len(attrs))
	groupPrefix := joinGroups(h.groups) // 生成分组前缀（如 "a.b."）
	for _, a := range attrs {
		// 为属性 key 加上分组前缀（如 key="x" → "a.b.x"）
		prefixed = append(prefixed, slog.Attr{
			Key:   groupPrefix + a.Key,
			Value: a.Value,
		})
	}
	return prefixed
}

func joinGroups(groups []string) string {
	prefix := ""
	for _, g := range groups {
		if prefix != "" {
			prefix += "."
		}
		prefix += g
	}
	if prefix != "" {
		prefix += "."
	}
	return prefix
}
