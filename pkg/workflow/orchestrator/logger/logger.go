package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/tobyrushton/COMP3931/pkg/workflow/orchestrator/bucket"
)

type Logger struct {
	ctx         context.Context
	bucket      bucket.Bucket
	buffer      *bytes.Buffer
	mu          sync.Mutex
	key         string
	flushTicker *time.Ticker
	flushCount  int
	attrs       []slog.Attr
}

func NewLogger(
	ctx context.Context,
	bucket bucket.Bucket,
	key string,
	flushInterval time.Duration,
) *Logger {
	l := &Logger{
		ctx:         ctx,
		bucket:      bucket,
		buffer:      &bytes.Buffer{},
		key:         key,
		flushTicker: time.NewTicker(flushInterval),
		attrs:       make([]slog.Attr, 0),
	}
	go l.startFlushLoop()
	return l
}

func (l *Logger) Handle(ctx context.Context, record slog.Record) error {
	data := map[string]any{
		"timestamp": record.Time.Format(time.RFC3339Nano),
		"level":     record.Level.String(),
		"message":   record.Message,
	}

	for _, attr := range l.attrs {
		data[attr.Key] = attr.Value.Any()
	}

	record.Attrs(func(attr slog.Attr) bool {
		data[attr.Key] = attr.Value.Any()
		return true
	})

	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	l.mu.Lock()
	l.buffer.Write(jsonData)
	l.buffer.WriteString("\n")
	l.mu.Unlock()

	return nil
}

func (l *Logger) Enabled(context.Context, slog.Level) bool {
	return true
}

func (l *Logger) WithGroup(name string) slog.Handler {
	return l
}

func (l *Logger) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &Logger{
		ctx:         l.ctx,
		bucket:      l.bucket,
		buffer:      l.buffer,
		key:         l.key,
		flushTicker: l.flushTicker,
		flushCount:  l.flushCount,
		attrs:       append(l.attrs, attrs...),
	}
}

func (l *Logger) Flush() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.buffer.Len() == 0 {
		return nil
	}

	filename := fmt.Sprintf("%s/%d.jsonl", l.key, l.flushCount)

	err := l.bucket.Put(l.ctx, filename, l.buffer)
	if err != nil {
		return err
	}

	l.buffer.Reset()
	l.flushCount++
	return nil
}

func (l *Logger) Close() error {
	l.flushTicker.Stop()
	return l.bucket.Close()
}

func (l *Logger) startFlushLoop() {
	for {
		select {
		case <-l.flushTicker.C:
			l.Flush()
		case <-l.ctx.Done():
			return
		}
	}
}
