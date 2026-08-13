package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	readline := bufio.NewReader(os.Stdin)
	fmt.Println("=== Destructuring Words ===")

	for {
		fmt.Print("\nType a sentence or random words to identificate word and its many counted (type 'c' to close program): ")
		val, _ := readline.ReadString('\n')
		val = strings.ToLower(strings.TrimSpace(val))

		if val == "c" {
			fmt.Println("Thank you for using the program. See you later!")
			break
		}

		destructure := strings.Fields(val)
		words := make(map[string]int)

		for _, value := range destructure {
			words[value] += 1
		}

		fmt.Println("\nThe words result: ")
		for idx, result := range words {
			fmt.Printf("%v : %v\n", idx, result)
		}
	}
}
