package main

import (
	"bytes"
	"fmt"
	"iter"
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

func isTree(ch byte) bool {
	return ch == '#'
}

func findNextTreesInLine(line []byte, startIndex int, endIndex int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := startIndex; i < endIndex; i++ {
			if !isTree(line[i]) {
				continue
			}
			if !yield(i) {
				// no need to check here, but it's good practice
				return
			}
		}
	}
}

func findNextEdges(lines [][]byte, startI int, startJ int, distance int, endI int, endJ int) bool {
	if startI+distance >= endI || startJ+distance >= endJ {
		return false
	}
	if !isTree(lines[startI+distance][startJ+distance]) {
		return false
	}
	if !isTree(lines[startI+distance][startJ]) {
		return false
	}
	return true
}

func findSquares(lines [][]byte) int {
	var count int = 0
	var ilen int = len(lines)
	var jlen int = len(lines[0]) // todas linhas do mesmo tamanho
	for i := range ilen {
		for j := range jlen {
			if isTree(lines[i][j]) {
				for k := range findNextTreesInLine(lines[i], j+1, jlen) {
					distance := k - j
					if findNextEdges(lines, i, j, distance, ilen, jlen) {
						//println("Found square at ", i, j, " with distance ", distance)
						count++
					}
				}
			}
		}
	}

	return count
}

func printLines(input [][]byte) {
	for _, line := range input {
		for _, c := range line {
			fmt.Printf("%c ", c)
		}
		fmt.Println()
	}
}

func main() {
	var input, err = readFile("input")
	if err != nil {
		panic(err)
	}
	//printLines(input)
	var count = findSquares(input)
	fmt.Printf("Found %d squares\n", count)
}
