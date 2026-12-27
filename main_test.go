package main

import (
	"fmt"
	"testing"
)

func BenchmarkRace(b *testing.B) {
	for _, p := range primitives {
		for _, threads := range []int{2, 4, 8} {
			b.Run(fmt.Sprintf("%s/%d", p.name, threads), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					p.run(threads, 1000)
				}
			})
		}
	}
}
