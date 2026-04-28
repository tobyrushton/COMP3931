package logger

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/tobyrushton/COMP3931/tests/fakes"
)

func TestLoggerFlushLoop(t *testing.T) {
	b := &fakes.FakeBucket{}

	l := NewLogger(
		t.Context(),
		b,
		"test",
		1*time.Second,
	)

	time.Sleep(1 * time.Second)
	assert.Equal(t, 0, b.PutCallCount())
	assert.Equal(t, 0, l.flushCount)

	l.Handle(
		t.Context(),
		slog.NewRecord(time.Now(), slog.LevelInfo, "test-log", 0),
	)

	time.Sleep(1 * time.Second)
	assert.Equal(t, 1, b.PutCallCount())
	assert.Equal(t, 1, l.flushCount)
}

func TestLoggerFlushError(t *testing.T) {
	b := &fakes.FakeBucket{}

	b.PutReturns(assert.AnError)

	l := NewLogger(
		t.Context(),
		b,
		"test",
		1*time.Second,
	)

	l.Handle(
		t.Context(),
		slog.NewRecord(time.Now(), slog.LevelInfo, "test-log", 0),
	)

	assert.ErrorIs(t, l.Flush(), assert.AnError)
}

func TestCloseStopsTicker(t *testing.T) {
	b := &fakes.FakeBucket{}

	l := NewLogger(
		t.Context(),
		b,
		"test",
		1*time.Second,
	)

	err := l.Close()
	assert.NoError(t, err)

	time.Sleep(1 * time.Second)
	assert.Equal(t, 0, b.PutCallCount())
}
