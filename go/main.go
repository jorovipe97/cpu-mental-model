package main

import (
	"fmt"
	"sync"
)

func simpleSum(elements []int) int {
	var sum int
	for _, element := range elements {
		sum += element
	}
	return sum
}

func twoSum(elements []int) int {
	var sum1 int
	var sum2 int
	var iterations = len(elements) / 2
	// Optimized: Process elements in pairs sequentially for better cache locality
	// while maintaining instruction-level parallelism with two independent accumulators
	// This creates two smaller serial dependency chains, increasing instruction-level parallelism
	for i := 0; i < iterations; i++ {
		sum1 += elements[2*i]   // Even indices: 0, 2, 4, ...
		sum2 += elements[2*i+1] // Odd indices: 1, 3, 5, ...
	}
	// Handle odd-length arrays
	if len(elements)%2 != 0 {
		sum1 += elements[len(elements)-1]
	}
	return sum1 + sum2
}

func simpleSumWithGoroutines(elements []int) int {
	ch := make(chan int)
	var wg sync.WaitGroup

	// We split the array into two halves and sum them concurrently
	wg.Add(2)
	go func() {
		sum := 0
		for i := 0; i < len(elements)/2; i++ {
			sum += elements[i]
		}
		ch <- sum
		wg.Done()
	}()
	go func() {
		sum := 0
		for i := len(elements) / 2; i < len(elements); i++ {
			sum += elements[i]
		}
		ch <- sum
		wg.Done()
	}()

	// This should be in a goroutine to avoid a deadlock
	// Producers block on send (no receiver).
	// Main blocks on wg.Wait() (waiting for producers to finish).
	// Producers can't finish because they're blocked on send.
	// Main can't proceed because producers haven't finished.
	go func() {
		wg.Wait()
		close(ch)
	}()

	sum := 0
	for value := range ch {
		sum += value
	}
	return sum
}

func fourSum(elements []int) int {
	var sum1 int
	var sum2 int
	var sum3 int
	var sum4 int
	var iterations = len(elements) / 4
	for i := 0; i < iterations; i++ {
		sum1 += elements[4*i]
		sum2 += elements[4*i+1]
		sum3 += elements[4*i+2]
		sum4 += elements[4*i+3]
	}

	// If iteration is not divisible by 4, add last elements to the sum
	// proccessedNumbers := 4 * iterations
	// if proccessedNumbers < len(elements) {
	// 	for i := proccessedNumbers; i < len(elements); i++ {
	// 		sum += elements[i]
	// 	}
	// }

	return sum1 + sum2 + sum3 + sum4
}

func EightSum(elements []int) int {
	var sum1 int
	var sum2 int
	var sum3 int
	var sum4 int
	var sum5 int
	var sum6 int
	var sum7 int
	var sum8 int
	var iterations = len(elements) / 8
	for i := 0; i < iterations; i++ {
		sum1 += elements[8*i]
		sum2 += elements[8*i+1]
		sum3 += elements[8*i+2]
		sum4 += elements[8*i+3]
		sum5 += elements[8*i+4]
		sum6 += elements[8*i+5]
		sum7 += elements[8*i+6]
		sum8 += elements[8*i+7]
	}

	// If iteration is not divisible by 8, add last elements to the sum
	sum := sum1 + sum2 + sum3 + sum4 + sum5 + sum6 + sum7 + sum8
	// proccessedNumbers := 8 * iterations
	// if proccessedNumbers < len(elements) {
	// 	for i := proccessedNumbers; i < len(elements); i++ {
	// 		sum += elements[i]
	// 	}
	// }
	return sum
}

func fourSumWithGoroutines(elements []int) int {
	ch := make(chan int)
	var wg sync.WaitGroup

	// We split the array into two halves and sum them concurrently
	wg.Add(2)
	go func() {
		var sum1 int
		var sum2 int
		var subArray = elements[:len(elements)/2]
		var iterations = len(subArray) / 2
		for i := 0; i < iterations; i++ {
			sum1 += subArray[2*i]
			sum2 += subArray[2*i+1]
		}
		ch <- sum1 + sum2
		wg.Done()
	}()
	go func() {
		var sum1 int
		var sum2 int
		var subArray = elements[len(elements)/2:]

		var iterations = len(subArray) / 2
		for i := 0; i < iterations; i++ {
			sum1 += subArray[2*i]
			sum2 += subArray[2*i+1]
		}
		ch <- sum1 + sum2
		wg.Done()
	}()

	// This should be in a goroutine to avoid a deadlock
	// Producers block on send (no receiver).
	// Main blocks on wg.Wait() (waiting for producers to finish).
	// Producers can't finish because they're blocked on send.
	// Main can't proceed because producers haven't finished.
	go func() {
		wg.Wait()
		close(ch)
	}()

	sum := 0
	for value := range ch {
		sum += value
	}
	return sum
}

func fourSumWith10Goroutines(elements []int) int {
	ch := make(chan int)
	var wg sync.WaitGroup

	wg.Add(10)
	for i := 0; i < 10; i++ {
		go func(idx int) {
			subArray := elements[idx*len(elements)/10 : (idx+1)*len(elements)/10]
			ch <- fourSum(subArray)
			wg.Done()
		}(i)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	sum := 0
	for value := range ch {
		sum += value
	}
	return sum
}

func fiveSum(elements []int) int {
	var sum1 int
	var sum2 int
	var sum3 int
	var sum4 int
	var sum5 int
	var iterations = len(elements) / 5
	for i := 0; i < iterations; i++ {
		sum1 += elements[5*i]
		sum2 += elements[5*i+1]
		sum3 += elements[5*i+2]
		sum4 += elements[5*i+3]
		sum5 += elements[5*i+4]
	}
	return sum1 + sum2 + sum3 + sum4 + sum5
}

func tenSum(elements []int) int {
	var sum1 int
	var sum2 int
	var sum3 int
	var sum4 int
	var sum5 int
	var sum6 int
	var sum7 int
	var sum8 int
	var sum9 int
	var sum10 int
	var iterations = len(elements) / 10

	for i := 0; i < iterations; i++ {
		sum1 += elements[10*i]
		sum2 += elements[10*i+1]
		sum3 += elements[10*i+2]
		sum4 += elements[10*i+3]
		sum5 += elements[10*i+4]
		sum6 += elements[10*i+5]
		sum7 += elements[10*i+6]
		sum8 += elements[10*i+7]
		sum9 += elements[10*i+8]
		sum10 += elements[10*i+9]
	}
	return sum1 + sum2 + sum3 + sum4 + sum5 + sum6 + sum7 + sum8 + sum9 + sum10
}

func main() {
	elements := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	sum := simpleSum(elements)
	fmt.Println("Simple Sum", sum)
}
