package main

import "fmt"

func main() {
	fmt.Print(MaxInt(23, 5))

}

func MaxInt(a, b int) int {
	if a >= b {
		return a
	}

	return b
}
