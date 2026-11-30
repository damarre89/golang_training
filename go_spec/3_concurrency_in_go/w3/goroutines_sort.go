package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
)

func merge(a, b []int) []int {
	out := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			out = append(out, a[i])
			i++
		} else {
			out = append(out, b[j])
			j++
		}
	}
	out = append(out, a[i:]...)
	return append(out, b[j:]...)
}

func main() {
	fmt.Println("Enter integers separated by spaces:")
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')

	var nums []int
	for _, f := range strings.Fields(line) {
		n, err := strconv.Atoi(f)
		if err != nil {
			fmt.Println("Invalid integer:", f)
			return
		}
		nums = append(nums, n)
	}

	// Split into 4 parts of approximately equal size
	var parts [4][]int
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		parts[i] = nums[i*len(nums)/4 : (i+1)*len(nums)/4]
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			fmt.Printf("Goroutine %d will sort: %v\n", i+1, parts[i])
			sort.Ints(parts[i])
		}(i)
	}
	wg.Wait()

	sorted := merge(merge(parts[0], parts[1]), merge(parts[2], parts[3]))
	fmt.Println("Sorted:", sorted)
}
