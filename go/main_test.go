package main

import (
	"fmt"
	"testing"
)

func TestSums(t *testing.T) {
	length := 100
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	sum := simpleSum(elements)
	if sum != 5050 {
		t.Errorf("Expected 5050, got %d", sum)
	}

	sum = twoSum(elements)
	if sum != 5050 {
		t.Errorf("Expected 5050, got %d", sum)
	}

	sum = fourSum(elements)
	if sum != 5050 {
		t.Errorf("Expected 5050, got %d", sum)
	}

	sum = tenSum(elements)
	if sum != 5050 {
		t.Errorf("Expected 5050, got %d", sum)
	}

	sum = fiveSum(elements)
	if sum != 5050 {
		t.Errorf("Expected 5050, got %d", sum)
	}

	// sum = EightSum(elements)
	// if sum != 5050 {
	// 	t.Errorf("Expected 5050, got %d", sum)
	// }

	fmt.Println("All sums are correct")
}

func TestSimpleSumWithGoroutines(t *testing.T) {
	length := 100
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	sum := simpleSumWithGoroutines(elements)
	if sum != 5050 {
		t.Errorf("Expected 5050, got %d", sum)
	}

	fmt.Println("All sums are correct")
}

// func TestTwoSumOddLength(t *testing.T) {
// 	length := 101
// 	elements := make([]int, length)
// 	for i := range elements {
// 		elements[i] = i + 1
// 	}

// 	sum := twoSum(elements)
// 	if sum != 5151 {
// 		t.Errorf("Expected 5050, got %d", sum)
// 	}

// 	fmt.Println("All sums are correct")
// }

// func TestFourSumOddLength(t *testing.T) {
// 	length := 101
// 	elements := make([]int, length)
// 	for i := range elements {
// 		elements[i] = i + 1
// 	}

// 	sum := fourSum(elements)
// 	if sum != 5151 {
// 		t.Errorf("Expected 5151, got %d", sum)
// 	}

// 	fmt.Println("All sums are correct")
// }

func TestFourSumWithGoroutines(t *testing.T) {
	length := 100
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	sum := fourSumWithGoroutines(elements)

	if sum != 5050 {
		t.Errorf("Expected 5050, got %d", sum)
	}

	fmt.Println("All sums are correct")
}

func TestFourSumWith4Goroutines(t *testing.T) {
	length := 100000000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	sum := fourSumWith10Goroutines(elements)
	if sum != 5_000_000_050_000_000 {
		t.Errorf("Expected 5000000050000000, got %d", sum)
	}

	fmt.Println("All sums are correct")
}

func BenchmarkSimpleSum_100(b *testing.B) {
	length := 100
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		simpleSum(elements)
	}
}

func BenchmarkTwoSum_100(b *testing.B) {
	length := 100
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		twoSum(elements)
	}
}

func BenchmarkFourSum_100(b *testing.B) {
	length := 100
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fourSum(elements)
	}
}

// BenchmarkTenSum_100 and BenchmarkFiveSum_100 demonstrate that more parallelism isn't always better.
// Despite having 10 independent accumulators that could theoretically be executed
// in parallel, this benchmark performs similarly to BenchmarkSimpleSum_100 (~33ns/op).
//
// Reasons for the performance regression:
//  1. Register pressure: 10 accumulator variables exceed available CPU registers,
//     causing register spills to memory, which is slower.
//  2. Instruction scheduling limits: While CPUs can execute multiple independent
//     operations in parallel, there's a limit to how many can be efficiently scheduled.
//     The sweet spot appears to be 2-4 accumulators (see BenchmarkTwoSum_100 and
//     BenchmarkFourSum_100 which are 2x and 3.5x faster respectively).
//  3. Strided memory access: tenSum accesses elements with stride=10, which is less
//     cache-friendly than sequential access patterns.
//
// This demonstrates the importance of understanding CPU architecture when optimizing:
// there's an optimal point for instruction-level parallelism before hitting resource limits.

func BenchmarkFiveSum_100(b *testing.B) {
	length := 100
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fiveSum(elements)
	}
}

// func BenchmarkEightSum_100(b *testing.B) {
// 	length := 100
// 	elements := make([]int, length)
// 	for i := range elements {
// 		elements[i] = i + 1
// 	}
// 	b.ResetTimer()
// 	for i := 0; i < b.N; i++ {
// 		EightSum(elements)
// 	}
// }

func BenchmarkTenSum_100(b *testing.B) {
	length := 100
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tenSum(elements)
	}
}

func BenchmarkSimpleSumWithGoroutines_100(b *testing.B) {
	length := 100
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		simpleSumWithGoroutines(elements)
	}
}

func BenchmarkFourSumWithGoroutines_100(b *testing.B) {
	length := 100
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fourSumWithGoroutines(elements)
	}
}

// L1 Cache
// Size of int: 8 bytes
// L1 cache: 64KB = 65536 bytes
// Minimum integers to exceed L1: 8193
// 16,000 integers = 128000 bytes = 125 KB
// In Go, int is platform-dependent. On 64-bit systems (like M1 Max),
// int is 64 bits (8 bytes). On 32-bit systems, it's 32 bits (4 bytes).

// Array of 8000 integers so fits in L1 cache

func BenchmarkSimpleSum_8000(b *testing.B) {
	length := 8000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		simpleSum(elements)
	}
}

func BenchmarkTwoSum_8000(b *testing.B) {
	length := 8000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		twoSum(elements)
	}
}

func BenchmarkFourSum_8000(b *testing.B) {
	length := 8000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fourSum(elements)
	}
}

func BenchmarkFiveSum_8000(b *testing.B) {
	length := 8000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fiveSum(elements)
	}
}

func BenchmarkEightSum_8000(b *testing.B) {
	length := 8000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		EightSum(elements)
	}
}

func BenchmarkTenSum_8000(b *testing.B) {
	length := 8000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tenSum(elements)
	}
}

func BenchmarkSimpleSumWithGoroutines_8000(b *testing.B) {
	length := 8000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		simpleSumWithGoroutines(elements)
	}
}

func BenchmarkFourSumWithGoroutines_8000(b *testing.B) {
	length := 8000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fourSumWithGoroutines(elements)
	}
}

// 16,000 integers = 128000 bytes = 125 KB so it doesn't fit in L1 cache
func BenchmarkSimpleSum_16000(b *testing.B) {
	length := 16000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		simpleSum(elements)
	}
}

func BenchmarkTwoSum_16000(b *testing.B) {
	length := 16000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		twoSum(elements)
	}
}

func BenchmarkFourSum_16000(b *testing.B) {
	length := 16000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fourSum(elements)
	}
}

func BenchmarkFiveSum_16000(b *testing.B) {
	length := 16000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fiveSum(elements)
	}
}

func BenchmarkEightSum_16000(b *testing.B) {
	length := 16000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		EightSum(elements)
	}
}

func BenchmarkTenSum_16000(b *testing.B) {
	length := 16000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tenSum(elements)
	}
}

func BenchmarkSimpleSumWithGoroutines_16000(b *testing.B) {
	length := 16000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		simpleSumWithGoroutines(elements)
	}
}

func BenchmarkFourSumWithGoroutines_16000(b *testing.B) {
	length := 16000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fourSumWithGoroutines(elements)
	}
}

// Big example with 1 million integers
func BenchmarkSimpleSum_1Million(b *testing.B) {
	length := 1000000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		simpleSum(elements)
	}
}

func BenchmarkTwoSum_1Million(b *testing.B) {
	length := 1000000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		twoSum(elements)
	}
}

func BenchmarkFourSum_1Million(b *testing.B) {
	length := 1000000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fourSum(elements)
	}
}

func BenchmarkFiveSum_1Million(b *testing.B) {
	length := 1000000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fiveSum(elements)
	}
}

func BenchmarkEightSum_1Million(b *testing.B) {
	length := 1000000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		EightSum(elements)
	}
}

func BenchmarkTenSum_1Million(b *testing.B) {
	length := 1000000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tenSum(elements)
	}
}

func BenchmarkSimpleSumWithGoroutines_1Million(b *testing.B) {
	length := 1000000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		simpleSumWithGoroutines(elements)
	}
}

func BenchmarkFourSumWithGoroutines_1Million(b *testing.B) {
	length := 1000000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fourSumWithGoroutines(elements)
	}
}

// Extra large example with 100 million integers
func BenchmarkSimpleSum_100Million(b *testing.B) {
	length := 100000000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		simpleSum(elements)
	}
}

func BenchmarkTwoSum_100Million(b *testing.B) {
	length := 100000000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		twoSum(elements)
	}
}

func BenchmarkFourSum_100Million(b *testing.B) {
	length := 100000000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fourSum(elements)
	}
}

func BenchmarkFiveSum_100Million(b *testing.B) {
	length := 100000000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fiveSum(elements)
	}
}

func BenchmarkEightSum_100Million(b *testing.B) {
	length := 100000000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		EightSum(elements)
	}
}

func BenchmarkTenSum_100Million(b *testing.B) {
	length := 100000000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tenSum(elements)
	}
}

func BenchmarkSimpleSumWithGoroutines_100Million(b *testing.B) {
	length := 100000000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		simpleSumWithGoroutines(elements)
	}
}

func BenchmarkFourSumWithGoroutines_100Million(b *testing.B) {
	length := 1000000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fourSumWithGoroutines(elements)
	}
}

func BenchmarkFourSumWith10Goroutines_100Million(b *testing.B) {
	length := 100000000
	elements := make([]int, length)
	for i := range elements {
		elements[i] = i + 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fourSumWith10Goroutines(elements)
	}
}
