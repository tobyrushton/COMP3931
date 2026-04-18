package dag

import "sync"

type DepTracker struct {
	mu       sync.Mutex
	expected map[string]struct{}
	complete map[string]struct{}
	ready    bool
}

func NewDepTracker() *DepTracker {
	return &DepTracker{
		expected: make(map[string]struct{}),
		complete: make(map[string]struct{}),
	}
}

func (t *DepTracker) MarkComplete(key string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.complete[key] = struct{}{}

	if !t.ready && t.isReady() {
		t.ready = true
		return true
	}
	return false
}

func (t *DepTracker) Expect(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.expected[key] = struct{}{}
}

func (t *DepTracker) isReady() bool {
	for key := range t.expected {
		if _, done := t.complete[key]; !done {
			return false
		}
	}
	return len(t.expected) > 0
}
