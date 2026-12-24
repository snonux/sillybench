package main

import (
	"math"
	"testing"
)

// The benchmarks store their results in these package level variables. Such a
// store is visible outside of the benchmark, so the compiler has to keep the
// arithmetic leading to it. Assigning to _ is not a use: the compiler removes
// the arithmetic as dead code, and only an empty loop gets measured.
var (
	sillyIntSink   int
	sillyFloatSink float64
)

// TestCPUSillyArithmetic guards against benchmarks which only measure an empty
// loop. The sinks start out as -1, which neither case expects, so that a
// benchmark discarding its result gets caught.
func TestCPUSillyArithmetic(t *testing.T) {
	for _, tt := range []struct {
		n         int
		wantInt   int     // Sum of the squares of 0 to n-1.
		wantFloat float64 // Mean of these squares, which the float steps work out to.
	}{
		{n: 0, wantInt: 0, wantFloat: 0}, // No iterations, so no arithmetic either.
		{n: 5, wantInt: 30, wantFloat: 6},
	} {
		sillyIntSink, sillyFloatSink = -1, -1
		BenchmarkCPUSilly1(&testing.B{N: tt.n})
		BenchmarkCPUSilly2(&testing.B{N: tt.n})
		if sillyIntSink != tt.wantInt {
			t.Errorf("BenchmarkCPUSilly1 with N=%d: got %d, want %d", tt.n, sillyIntSink, tt.wantInt)
		}
		if math.Abs(sillyFloatSink-tt.wantFloat) > 1e-9 {
			t.Errorf("BenchmarkCPUSilly2 with N=%d: got %v, want %v", tt.n, sillyFloatSink, tt.wantFloat)
		}
	}
}

func BenchmarkCPUSilly1(b *testing.B) {
	var sillyResult int
	for i := 0; i < b.N; i++ {
		// Sum up, so that the result depends on the multiplication of every
		// iteration and not only on the last one. The sum wraps around for a
		// large b.N, which is fine as only the work matters here.
		sillyResult += i * i
	}
	sillyIntSink = sillyResult
}

func BenchmarkCPUSilly2(b *testing.B) {
	var sillyResult float64
	for i := 0; i < b.N; i++ {
		sillyResult += float64(i)
		sillyResult *= float64(i)
		divisor := float64(i) + 1
		if divisor > 0 {
			sillyResult /= divisor
		}
	}
	sillyFloatSink = sillyResult
}
