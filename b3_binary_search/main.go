// B3 - Binary Search
// Scenario: "Locating a user ID in a sorted database of 1 million registered users."
//
// Pseudocode:
//   low = 0, high = n-1
//   while low <= high:
//     mid = (low + high) / 2
//     if A[mid] == target: return mid
//     else if A[mid] < target: low = mid + 1
//     else: high = mid - 1
//   return -1
//
// Complexity:
//   Best:    O(1)     - target is at the middle
//   Average: O(log n)
//   Worst:   O(log n)
//   Space:   O(1)
//
// Why it fits: A sorted database of 1M users needs at most log2(1,000,000) = ~20
// comparisons. Linear search would need up to 1,000,000. Huge difference.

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
