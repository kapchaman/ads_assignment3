// B1 - Hashing (Modulo) with Linear Probing
// Scenario: "Creating a fast-access cache for a web server's session tokens."
//
// Hash function: h(k) = k mod 7
// Table size:    M = 7
// Collision:     Linear Probing (try next slot)
//
// Pseudocode:
//   insert(table, key):
//     index = key % M
//     while table[index] is occupied:
//       index = (index + 1) % M
//     table[index] = key
//
// Complexity:
//   Average: O(1) for insert/search (when load factor < 0.7)
//   Worst:   O(n) (all keys collide)
//   Space:   O(M)
//
// Why it fits: Web session lookups need to be instant. Hash tables give O(1)
// average access — perfect for caches.

package main

import "fmt"

func main() {
	dataset := []int{32, 55, 34, 60, 91, 62, 54, 75, 80, 50}
	M := 7

	fmt.Println("Hashing with Linear Probing")
	fmt.Printf("Table size M = %d, hash function h(k) = k mod %d\n\n", M, M)

	// -1 means empty
	table := make([]int, M)
	for i := range table {
		table[i] = -1
	}

	for _, key := range dataset {
		idx := key % M
		fmt.Printf("Insert %d: h(%d) = %d mod %d = %d", key, key, key, M, idx)

		if table[idx] == -1 {
			table[idx] = key
			fmt.Println(" -> placed")
		} else {
			fmt.Printf(" -> collision with %d", table[idx])
			// linear probing
			original := idx
			placed := false
			for {
				idx = (idx + 1) % M
				if idx == original {
					fmt.Println(" -> table full, can't insert!")
					break
				}
				if table[idx] == -1 {
					table[idx] = key
					fmt.Printf(" -> probe to slot %d -> placed\n", idx)
					placed = true
					break
				}
			}
			if !placed && idx == original {
				continue
			}
		}
	}

	fmt.Println()
	fmt.Println("Final hash table:")
	for i := 0; i < M; i++ {
		if table[i] == -1 {
			fmt.Printf("  slot %d: empty\n", i)
		} else {
			fmt.Printf("  slot %d: %d  (original hash: %d mod %d = %d)\n",
				i, table[i], table[i], M, table[i]%M)
		}
	}

	fmt.Println()
	fmt.Println("Note: 10 elements into 7 slots means overflow.")
	fmt.Println("In practice, resize the table when load factor > 0.7.")
}
