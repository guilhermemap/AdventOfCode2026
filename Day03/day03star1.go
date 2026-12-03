package main

import (
	"bytes"
	"fmt"
	"os"
)

func readFile(filename string) ([][]byte, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	// trimspace problably unnecessary, just to remove last \n
	lines := bytes.Split(bytes.TrimSpace(content), []byte("\n"))

	return lines, nil
}

func main() {
	var input, err = readFile("input")
	if err != nil {
		panic(err)
	}

	for _, line := range input {
		for _, c := range line {
			fmt.Printf("%c ", c)
		}
		fmt.Println()
	}
}
