package main

import (
	"bufio"
	"fmt"
	"os"
)

var N = 141

func part1(in *bufio.Reader, out *bufio.Writer) error {
	grid := make([][]int, N)
	for i := range grid {
		grid[i] = make([]int, N)
	}

	var ln string
	fmt.Fscanln(in, &ln)
	n := len(ln)

	for j := range n {
		if ln[j] == byte('#') {
			grid[0][j] = 1
		}
	}
	for i := 1; i < n; i++ {
		fmt.Fscanln(in, &ln)
		for j := 0; j < n; j++ {
			if ln[j] == byte('#') {
				grid[i][j] = 1
			}
		}
	}

	// for i := range n {
	// 	for j := range n {
	// 		fmt.Fprint(out, grid[i][j])
	// 	}
	// 	fmt.Fprintln(out)
	// }

	// iterate each row. pair up two hashes, check if pair forms a square scanning down
	// O(n + n^^2)
	total := 0
	for row := range n {
		for i := range n {
			if grid[row][i] != 1 {
				continue
			}
			for j := i + 1; j < n; j++ {
				if grid[row][j] != 1 {
					continue
				}
				if row+(j-i) < n && grid[row+(j-i)][i] == 1 && grid[row+(j-i)][j] == 1 {
					total++
				}
				// fmt.Fprintln(out, row, " ", i, " ", j, " ", total)

			}
		}
	}

	fmt.Fprintln(out, total)

	return nil
}

func part2(in *bufio.Reader, out *bufio.Writer) error {
	return nil
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	part1(in, out)
	// part2(in, out)
}
