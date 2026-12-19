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

	for i := range n {
		for j := range n {
			fmt.Fprint(out, grid[i][j])
		}
		fmt.Fprintln(out)
	}

	// for each #, for each # to the right, check if can form a square
	total := 0
	for r1 := range n {
		for c1 := range n {
			if grid[r1][c1] != 1 {
				continue
			}

			for r2 := r1 + 1; r2 < n; r2++ {
				for c2 := c1; c2 < n; c2++ {
					if grid[r2][c2] != 1 {
						continue
					}

					rdif, cdif := abs(r1, r2), abs(c1, c2)
					r3, c3 := r2+cdif, c2-rdif
					r4, c4 := r1+cdif, c1-rdif
					if r3 >= n || c3 < 0 || r4 >= n || c4 < 0 {
						continue
					}

					if grid[r3][c3] == 1 && grid[r4][c4] == 1 {
						// fmt.Fprintln(out, "(", r1, ",", c1, ")")
						// fmt.Fprintln(out, "(", r2, ",", c2, ")")
						// fmt.Fprintln(out, "(", r3, ",", c3, ")")
						// fmt.Fprintln(out, "(", r4, ",", c4, ")")
						// fmt.Fprintln(out)
						total++
					}
				}
			}
		}
	}

	fmt.Fprintln(out, total)

	return nil
}

func abs(a int, b int) int {
	if a < b {
		return b - a
	}
	return a - b
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	// part1(in, out)
	part2(in, out)
}
