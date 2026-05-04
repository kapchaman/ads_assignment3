package main

import (
	"fmt"
	"sort"
)

func main() {
	original := []int{32, 55, 34, 60, 91, 62, 54, 75, 80, 50}
	target := 50 // Secondary Target T2

	// Step 1: Sort
	a := make([]int, len(original))
	copy(a, original)
	sort.Ints(a)

	fmt.Println("Binary Search")
	fmt.Println("Original:", original)
	fmt.Println("Sorted:  ", a)
	fmt.Println("Target:  ", target)
	fmt.Println()

	// Step 2: Search
	low, high := 0, len(a)-1
	step := 0

	for low <= high {
		step++
		mid := (low + high) / 2
		fmt.Printf("  step %d: low=%d high=%d mid=%d -> a[%d]=%d",
			step, low, high, mid, mid, a[mid])

		if a[mid] == target {
			fmt.Println(" == target -> FOUND!")
			fmt.Printf("\nTarget %d found at index %d (in sorted array)\n", target, mid)
			fmt.Printf("Total steps: %d\n", step)
			return
		} else if a[mid] < target {
			fmt.Println(" < target -> search right half")
			low = mid + 1
		} else {
			fmt.Println(" > target -> search left half")
			high = mid - 1
		}
	}

	fmt.Printf("\nTarget %d not found. Steps: %d\n", target, step)
}
