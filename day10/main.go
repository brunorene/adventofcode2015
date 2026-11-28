package main

import (
	_ "embed"
	"fmt"
	"os"
)

func main() {
	res, err := part1("1321131112", 40)
	if err != nil {
		fmt.Printf("part 1 error: %s", err)
		os.Exit(1)
	}

	fmt.Printf("part 1: %d\n", res)

	res, err = part1("1321131112", 50)

	if err != nil {
		fmt.Printf("part 2 error: %s", err)
		os.Exit(2)
	}

	fmt.Printf("part 2: %d", res)
}
