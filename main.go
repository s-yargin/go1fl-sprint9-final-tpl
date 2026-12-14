package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size < 1 {
		return []int{}
	}

	slice := make([]int, size)

	for i := range size {
		slice[i] = rand.Int() // Int возвращает неотрицательное целое число
	}

	return slice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) < 1 {
		return 0
	}

	m := data[0]
	for _, v := range data[1:] {
		if v > m {
			m = v
		}
	}

	return m
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) < 1 {
		return 0
	}

	var wg sync.WaitGroup

	maxValues := make([]int, CHUNKS)
	chunkSize := len(data) / CHUNKS

	for i := range CHUNKS {
		start := i * chunkSize
		end := start + chunkSize

		// последний срез забирает остаток, если len(data) не кратна CHUNKS
		if i == CHUNKS-1 {
			end = len(data)
		}

		wg.Add(1)
		go func(index int, chunk []int) {
			defer wg.Done()

			// на случай если в maxChunks передадут короткий слайс с отрицательными числами
			if len(chunk) < 1 {
				maxValues[index] = data[0]
				return
			}

			maxValues[index] = maximum(chunk)
		}(i, data[start:end])
	}

	wg.Wait()
	return maximum(maxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
