package gate

import (
	"github.com/LYH2263/go-token-bucket/internal/bucket"
	"github.com/LYH2263/go-token-bucket/internal/metrics"
)

type Gate struct {
	B *bucket.Bucket
	Pass metrics.Counter
	Deny metrics.Counter
}

func New(b *bucket.Bucket) *Gate { return &Gate{B: b} }

func (g *Gate) Allow(key string) bool {
	_ = key
	if g.B.Take(1) {
		g.Pass.Inc()
		return true
	}
	g.Deny.Inc()
	return false
}
