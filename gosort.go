// Nihad Naghizade 251ADB080
// Resources used:ChatGPT(this conversation) Go math package documentation.
// Link:https://chatgpt.com/share/6b1f29aa-419c-83eb-9ae1-425636fb8aaa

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
	StudentName    = "Nihad"
	StudentSurname = "Naghizade"
	StudentID      = "251ADB080"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)


//ChatGPT:I enquire how one calculates the ceiling value of the square root in Go
// The mathpackage was utilize in implementing the required formula
func ChunkCount(n int) int {
	// TODO
	count := int(math.Ceil(math.Sqrt(float64(n))))
	if count < 4 {
		return 4
	}
	return count
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
// ChatGPT suggested using division and remainder here.
// This way the extra numbers go to the first chunks
func SplitChunks(nums []int, k int) [][]int {
	// TODO
	if k <= 0 {
		return nil
	}
	chunks := make([][]int, k)
	baseSize := len(nums) / k
	remainder := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		size := baseSize
		if i < remainder {
			size++
		}
		end := start + size
		chunks[i] = append([]int(nil), nums[start:end]...)
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)

// I got some help from ChatGPT to understand the merge logic
// The two indexes makes it easier to compare the numbers
func MergeTwo(a, b []int) []int {
	// TODO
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

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7

// AI helped me understand that I can reuse MergeTwo
// instead of writing the same logic again.
func MergeAll(chunks [][]int) []int {
	// TODO
	result := []int{}
	for _, chunk := range chunks {
		result = MergeTwo(result, chunk)
	}
	return result
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// TODO
	// ChatGPT helped me with WaitGroup
// It waits until all chunks are finished sorting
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
// nums itself must not change.                                        (grade 9

// I used the suggested order to connect all the functions together.
func ConcurrentSort(nums []int) []int {
	// TODO
	chunksCount := ChunkCount(len(nums))
	chunks := SplitChunks(nums, chunksCount)
	SortChunks(chunks, SortChunk)
	result := MergeAll(chunks)
	return result
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)

// ChatGPT explained how to read the text line by line
// and handle invalid numbers.
func ParseNumbers(text string) ([]int, error) {
	// TODO
	lines := strings.Split(text, "\n")
	numbers := []int{}
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		number, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		numbers = append(numbers, number)
	}
	return numbers, nil
}
