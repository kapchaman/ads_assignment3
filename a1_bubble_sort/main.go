package main

import "fmt"

func main() {
	a := []int{32, 55, 34, 60, 91, 62, 54, 75, 80, 50}
	n := len(a)

	fmt.Println("Bubble Sort")
	fmt.Println("Initial:", a)
	fmt.Println()

	for i := 0; i < n-1; i++ {
		swapped := false
		fmt.Printf("Pass %d:\n", i+1)

		for j := 0; j < n-1-i; j++ {
			if a[j] > a[j+1] {
				fmt.Printf("  a[%d]=%d > a[%d]=%d -> swap\n", j, a[j], j+1, a[j+1])
				a[j], a[j+1] = a[j+1], a[j]
				swapped = true
			}
		}

		fmt.Printf("  Result: %v\n\n", a)

		if i+1 == 3 {
			fmt.Println("  (first 3 passes shown)")
			fmt.Println()
			// finish sorting silently
			for ii := i + 1; ii < n-1; ii++ {
				sw := false
				for j := 0; j < n-1-ii; j++ {
					if a[j] > a[j+1] {
						a[j], a[j+1] = a[j+1], a[j]
						sw = true
					}
				}
				if !sw {
					break
				}
			}
			break
		}

		if !swapped {
			fmt.Println("No swaps happened -> EARLY EXIT (array is sorted)")
			break
		}
	}

	fmt.Println("Sorted:", a)
	fmt.Println()
	fmt.Println("Early Exit explanation:")
	fmt.Println("  We track a 'swapped' flag each pass.")
	fmt.Println("  If a full pass makes zero swaps, the array is already sorted,")
	fmt.Println("  so we stop early. This gives O(n) best case instead of O(n^2).")
}
