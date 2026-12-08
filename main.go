package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 10_000_000
	CHUNKS = 8
)

func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	elements := make([]int, size)
	for i := range elements {
		elements[i] = rand.Intn(1_000_000) + 1
	}

	return elements
}

func maximum(elements []int) int {
	if len(elements) == 0 {
		return 0
	}

	maxValue := elements[0]
	for _, value := range elements[1:] {
		if value > maxValue {
			maxValue = value
		}
	}

	return maxValue
}

func maxChunks(elements []int) int {
	if len(elements) == 0 {
		return 0
	}

	if len(elements) < CHUNKS {
		return maximum(elements)
	}

	chunkSize := len(elements) / CHUNKS
	maxValues := make([]int, CHUNKS)

	var wg sync.WaitGroup
	wg.Add(CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize

		if i == CHUNKS-1 {
			end = len(elements)
		}

		go func(index int, chunk []int) {
			defer wg.Done()
			maxValues[index] = maximum(chunk)
		}(i, elements[start:end])
	}

	wg.Wait()
	return maximum(maxValues)
}

func main() {
	elements := generateRandomElements(SIZE)

	start := time.Now()
	singleMax := maximum(elements)
	singleDuration := time.Since(start)

	start = time.Now()
	parallelMax := maxChunks(elements)
	parallelDuration := time.Since(start)

	fmt.Printf("Number of elements: %d\n", len(elements))
	fmt.Printf("Single-thread maximum: %d\n", singleMax)
	fmt.Printf("Single-thread time: %d µs\n", singleDuration.Microseconds())
	fmt.Println()
	fmt.Printf("Parallel maximum (%d chunks): %d\n", CHUNKS, parallelMax)
	fmt.Printf("Parallel time: %d µs\n", parallelDuration.Microseconds())
	if singleMax != parallelMax {
		fmt.Println("WARNING: results do not match")
	}
}
