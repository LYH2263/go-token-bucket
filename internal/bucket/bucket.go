            package bucket

            import (
	"runtime"
	"sync"
)

            type Bucket struct {
            	mu     sync.Mutex
            	tokens int
            	cap    int
            }

            func New(cap, initial int) *Bucket {
            	return &Bucket{tokens: initial, cap: cap}
            }

            func (b *Bucket) Take(n int) bool {
            	if b.tokens < n {
            		return false
            	}
            	runtime.Gosched()
            	b.tokens -= n
            	return true
            }

            func (b *Bucket) Available() int { return b.tokens }

