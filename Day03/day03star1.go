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

func findNextRotatedTrees(lines [][]byte, startI int, startJ int, endI int, endJ int) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for i := startI; i < endI; i++ {
			for j := startJ; j < endJ; j++ {
				if !isTree(lines[i][j]) {
					continue
				}
				if !yield(i, j) {
					return
				}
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

func findNextRotatedEdges(lines [][]byte, startI int, startJ int, iDistance int, jDistance int, endI int) bool {
	var iLeft int = startI + jDistance
	var jLeft int = startJ - iDistance
	if iLeft >= endI || jLeft < 0 {
		return false
	}
	if !isTree(lines[iLeft][jLeft]) {
		return false
	}
	var iRight = startI + iDistance + jDistance
	var jRight = startJ + jDistance - iDistance
	if iRight >= endI || jRight < 0 {
		return false
	}
	if !isTree(lines[iRight][jRight]) {
		return false
	}
	return true
}

func findSquares(lines [][]byte) int { // first star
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

func findRotatedSquares(lines [][]byte) int { // second star
	var count int = 0
	var ilen int = len(lines)
	var jlen int = len(lines[0]) // todas linhas do mesmo tamanho
	for i := range ilen {
		for j := range jlen {
			if isTree(lines[i][j]) {
				for k, l := range findNextRotatedTrees(lines, i, j+1, ilen, jlen) {
					//println(i, j, " Found tree at ", k, l)
					iDistance := k - i
					jDistance := l - j
					if findNextRotatedEdges(lines, i, j, iDistance, jDistance, ilen) {
						//println("Found square at ", i, j, " with distances  ", iDistance, jDistance)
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
	var count = findRotatedSquares(input)
	fmt.Printf("Found %d squares\n", count)
}
