package bucket_test

import (
	"testing"

	"github.com/LYH2263/go-token-bucket/internal/bucket"
)

func TestTakeBasic(t *testing.T) {
	b := bucket.New(3, 3)
	if !b.Take(2) || b.Available() != 1 {
		t.Fatal("basic take")
	}
	if b.Take(2) {
		t.Fatal("should deny")
	}
}
