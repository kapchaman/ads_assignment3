// A3 - Merge Sort (Divide & Conquer)
// Scenario: "Merging huge logs from two different servers into one chronological file."
//
// Pseudocode:
//   mergeSort(A, left, right):
//     if left >= right: return
//     mid = (left + right) / 2
//     mergeSort(A, left, mid)
//     mergeSort(A, mid+1, right)
//     merge(A, left, mid, right)
//
//   merge(A, left, mid, right):
//     create L = A[left..mid], R = A[mid+1..right]
//     compare front of L and R, pick smaller, repeat
//
// Complexity:
//   Time:  O(n log n) for all cases
//   Space: O(n) - needs temp arrays for merging
//
// Why it fits: Each server's log is already sorted by time. Merging two sorted
// sequences is exactly what Merge Sort does. Stable sort preserves order of
// same-timestamp entries.

package main

import (
	"fmt"
	"strings"
)

var depth int

func mergeSort(a []int, left, right int) {
	indent := strings.Repeat("  ", depth)
	fmt.Printf("%sdivide [%d..%d] = %v\n", indent, left, right, a[left:right+1])

	if left >= right {
		return
	}

	mid := (left + right) / 2
	depth++
	mergeSort(a, left, mid)
	mergeSort(a, mid+1, right)
	depth--

	merge(a, left, mid, right)
	fmt.Printf("%s -> merged: %v\n", indent, a[left:right+1])
}

func merge(a []int, left, mid, right int) {
	L := make([]int, mid-left+1)
	R := make([]int, right-mid)
	copy(L, a[left:mid+1])
	copy(R, a[mid+1:right+1])

	i, j, k := 0, 0, left
	for i < len(L) && j < len(R) {
		if L[i] <= R[j] {
			a[k] = L[i]
			i++
		} else {
			a[k] = R[j]
			j++
		}
		k++
	}
	for i < len(L) {
		a[k] = L[i]
		i++
		k++
	}
	for j < len(R) {
		a[k] = R[j]
		j++
		k++
	}
}

func main() {
	a := []int{32, 55, 34, 60, 91, 62, 54, 75, 80, 50}

	fmt.Println("Merge Sort")
	fmt.Println("Initial:", a)
	fmt.Println()
	fmt.Println("Recursion tree (divide & merge):")
	fmt.Println()

	depth = 0
	mergeSort(a, 0, len(a)-1)

	fmt.Println()
	fmt.Println("Sorted:", a)

	// Demonstrate the final merge with pointer movements
	fmt.Println()
	fmt.Println("Final merge demo (two sorted halves):")
	L := []int{32, 34, 55, 60, 91}
	R := []int{50, 54, 62, 75, 80}
	fmt.Println("  L:", L)
	fmt.Println("  R:", R)
	fmt.Println()

	i, j := 0, 0
	var result []int
	step := 1
	for i < len(L) && j < len(R) {
		if L[i] <= R[j] {
			fmt.Printf("  step %d: L[%d]=%d <= R[%d]=%d -> pick %d\n", step, i, L[i], j, R[j], L[i])
			result = append(result, L[i])
			i++
		} else {
			fmt.Printf("  step %d: L[%d]=%d >  R[%d]=%d -> pick %d\n", step, i, L[i], j, R[j], R[j])
			result = append(result, R[j])
			j++
		}
		step++
	}
	for i < len(L) {
		fmt.Printf("  step %d: copy remaining L[%d]=%d\n", step, i, L[i])
		result = append(result, L[i])
		i++
		step++
	}
	for j < len(R) {
		fmt.Printf("  step %d: copy remaining R[%d]=%d\n", step, j, R[j])
		result = append(result, R[j])
		j++
		step++
	}
	fmt.Println()
	fmt.Println("  Result:", result)
}
