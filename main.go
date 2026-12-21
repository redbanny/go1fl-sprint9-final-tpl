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
	if size <= 0 {
		return []int{}
	}

	rnd := rand.NewSource(time.Now().Unix())
	var data = make([]int, size)

	for i := 0; i < size; i++ {
		data[i] = int(rnd.Int63())
	}

	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	var maxNum int

	for i := 0; i < len(data); i++ {
		if data[i] > maxNum || maxNum == 0 {
			maxNum = data[i]
		}
	}

	return maxNum
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	var wg sync.WaitGroup
	var maxNum int

	results := make([]int, CHUNKS)
	chunkSize := len(data) / CHUNKS

	wg.Add(CHUNKS)
	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize

		if i == CHUNKS-1 {
			end = len(data) // последняя часть берёт всё до конца
		}

		partData := data[start:end]

		go func(data []int) {
			defer wg.Done()
			max := maximum(partData)
			results[i] = max
		}(partData)
	}

	wg.Wait()

	maxNum = maximum(results)

	return maxNum
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	data := generateRandomElements(SIZE)
	if len(data) == 0 {
		return
	}

	fmt.Println("Ищем максимальное значение в один поток")

	startTime := time.Now()
	max := maximum(data)
	elapsed := time.Since(startTime)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)

	startTime = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(startTime)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
