package dag

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDepTracker(t *testing.T) {
	tracker := NewDepTracker()
	tracker.Expect("a")
	tracker.Expect("b")

	complete := tracker.MarkComplete("a")
	assert.False(t, complete)

	complete = tracker.MarkComplete("b")
	assert.True(t, complete)
}
