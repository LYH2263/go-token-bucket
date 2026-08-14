package bucket

import "sync"

type Bucket struct {
	mu     sync.Mutex
	tokens int
	cap    int
}

func New(cap, initial int) *Bucket {
	return &Bucket{tokens: initial, cap: cap}
}

func (b *Bucket) Take(n int) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.tokens < n {
		return false
	}
	b.tokens -= n
	return true
}

func (b *Bucket) Available() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.tokens
}

