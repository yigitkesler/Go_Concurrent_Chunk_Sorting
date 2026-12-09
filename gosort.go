// Yigit Kesler 251ADB030
// Resources used: Rtu lab instructions, Chatgpt (conversation link:https://chatgpt.com/share/6b197b90-57b4-83ed-ba37-27fac4281b06)

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Yigit"
	StudentSurname = "Kesler"
	StudentID      = "251ADB030"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
// AI (Chatgpt): Prompt: "I wrote the ChunkCount function can you check if it's correct"
// Used to check the function.
// Link: https://chatgpt.com/share/6b197b90-57b4-83ed-ba37-27fac4281b06
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}
	return int(math.Ceil(math.Sqrt(float64(n))))
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
// AI (Chatgpt): Prompts:
// "if the numbers cant be divided equally how should I distribute the remaining elements ı use modulo is it true"
// "How can I make the larger chunks come first"
// Used to understand the distribution of remaining elements.
// Link: https://chatgpt.com/share/6b197b90-57b4-83ed-ba37-27fac4281b06
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	size := len(nums) / k
	extra := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		end := start + size
		if i < extra {
			end++
		}
		chunks[i] = nums[start:end:end]
		start = end
	}

	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	result = append(result, a[i:]...)
	result = append(result, b[j:]...)

	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
// AI (Chatgpt): Prompts:
// "The MergeAll function calls itself. How does that work"
// "Is it correct to return nil when there are no chunks"
// Used to understand recursion and empty chunks.
// Link: https://chatgpt.com/share/6b197b90-57b4-83ed-ba37-27fac4281b06
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}
	if len(chunks) == 1 {
		return MergeTwo(nil, chunks[0])
	}

	mid := len(chunks) / 2
	left := MergeAll(chunks[:mid])
	right := MergeAll(chunks[mid:])

	return MergeTwo(left, right)
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// AI (Chatgpt): Prompts:
// "Why do we use wg.Add(1) before starting the goroutine"
// "What happens if I don't use wg.Wait()"
// Used to understand WaitGroup and goroutines.
// Link:https://chatgpt.com/share/6b197b90-57b4-83ed-ba37-27fac4281b06
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}

	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	numbers := make([]int, len(nums))
	copy(numbers, nums)

	k := ChunkCount(len(numbers))
	chunks := SplitChunks(numbers, k)
	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	var numbers []int
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}

		numbers = append(numbers, n)
	}

	return numbers, nil
}
