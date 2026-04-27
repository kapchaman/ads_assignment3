// A2 - Heap Sort
// Scenario: "Managing a CPU task scheduler where tasks have different priority levels."
//
// Pseudocode:
//   Build Max-Heap:
//     for i = n/2-1 downto 0: heapify(A, n, i)
//   Sort:
//     for i = n-1 downto 1: swap A[0] with A[i], heapify(A, i, 0)
//
//   heapify(A, n, i):
//     largest = i, left = 2i+1, right = 2i+2
//     if left < n and A[left] > A[largest]: largest = left
//     if right < n and A[right] > A[largest]: largest = right
//     if largest != i: swap A[i] and A[largest], heapify(A, n, largest)
//
// Complexity:
//   Build heap: O(n)
//   Overall:    O(n log n) for all cases
//   Space:      O(1) - in-place
//
// Why it fits: A CPU scheduler needs to always pick the highest-priority task.
// Max-Heap gives O(1) access to the max and O(log n) removal — perfect for priority queues.

package main

import "fmt"

func heapify(a []int, n, i int, verbose bool) {
	largest := i
	left := 2*i + 1
	right := 2*i + 2

	if left < n && a[left] > a[largest] {
		largest = left
	}
	if right < n && a[right] > a[largest] {
		largest = right
	}

	if largest != i {
		if verbose {
			fmt.Printf("  swap a[%d]=%d with a[%d]=%d\n", i, a[i], largest, a[largest])
		}
		a[i], a[largest] = a[largest], a[i]
		heapify(a, n, largest, verbose)
	}
}

func main() {
	a := []int{32, 55, 34, 60, 91, 62, 54, 75, 80, 50}
	n := len(a)

	fmt.Println("Heap Sort")
	fmt.Println("Initial:", a)
	fmt.Println()

	// Step 1: Build Max-Heap
	fmt.Println("Step 1: Build Max-Heap (start from last non-leaf, go up)")
	for i := n/2 - 1; i >= 0; i-- {
		fmt.Printf(" heapify at index %d (value %d):\n", i, a[i])
		heapify(a, n, i, true)
	}
	fmt.Println()
	fmt.Println("Max-Heap:", a)
	fmt.Printf("Root (max) = %d\n\n", a[0])

	// Step 2: First extract-max
	fmt.Println("Step 2: First extract-max")
	fmt.Printf("  swap root %d with last element %d\n", a[0], a[n-1])
	a[0], a[n-1] = a[n-1], a[0]
	fmt.Printf("  extracted: %d (now fixed at end)\n", a[n-1])
	fmt.Println("  array:", a)
	fmt.Println("  re-heapify remaining:")
	heapify(a, n-1, 0, true)
	fmt.Println("  array:", a)
	fmt.Println()

	// Finish sorting silently
	for i := n - 2; i > 0; i-- {
		a[0], a[i] = a[i], a[0]
		heapify(a, i, 0, false)
	}

	fmt.Println("Sorted:", a)
}
