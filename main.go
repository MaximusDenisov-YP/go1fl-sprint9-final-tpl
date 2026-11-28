package main

import (
	"fmt"
	"math"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

func generateRandomElements(size int) []int {
	if size <= 0 {
		return nil
	}

	numbers := make([]int, size)
	for position := range numbers {
		numbers[position] = rand.Intn(math.MaxInt) + 1
	}
	return numbers
}

func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	largest := data[0]
	for _, number := range data[1:] {
		if number > largest {
			largest = number
		}
	}
	return largest
}

func maxChunks(data []int) int {
	if len(data) < CHUNKS {
		return maximum(data)
	}

	partLength := len(data) / CHUNKS
	partMaxima := make([]int, CHUNKS)

	var workers sync.WaitGroup
	workers.Add(CHUNKS)
	for partIndex := range partMaxima {
		from := partIndex * partLength
		to := from + partLength
		if partIndex == CHUNKS-1 {
			to = len(data)
		}

		go func(part []int, resultIndex int) {
			defer workers.Done()
			partMaxima[resultIndex] = maximum(part)
		}(data[from:to], partIndex)
	}
	workers.Wait()

	return maximum(partMaxima)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	numbers := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	startedAt := time.Now()
	maxValue := maximum(numbers)
	elapsed := time.Since(startedAt).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d microseconds\n", maxValue, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	startedAt = time.Now()
	maxValue = maxChunks(numbers)
	elapsed = time.Since(startedAt).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d microseconds\n", maxValue, elapsed)
}
