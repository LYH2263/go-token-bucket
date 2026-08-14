package main

import (
	"fmt"
	"os"

	"github.com/LYH2263/go-token-bucket/internal/bucket"
	"github.com/LYH2263/go-token-bucket/internal/gate"
)

func main() {
	b := bucket.New(10, 10)
	g := gate.New(b)
	ok := 0
	for i := 0; i < 20; i++ {
		if g.Allow("demo") {
			ok++
		}
	}
	fmt.Fprintln(os.Stdout, ok)
}
