package gate_test

import (
	"sync"
	"testing"

	"github.com/LYH2263/go-token-bucket/internal/bucket"
	"github.com/LYH2263/go-token-bucket/internal/gate"
)

func TestConcurrentAllowRespectsCapacity(t *testing.T) {
	for round := 0; round < 50; round++ {
		b := bucket.New(1, 1)
		g := gate.New(b)
		var wg, start sync.WaitGroup
		start.Add(1)
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				start.Wait()
				_ = g.Allow("k")
			}()
		}
		start.Done()
		wg.Wait()
		if g.Pass.Get() > 1 {
			t.Fatalf("round %d: pass=%d want <=1", round, g.Pass.Get())
		}
	}
}
