package main

import (
	"bufio"
	"fmt"
	"os"
)

func part1(in *bufio.Reader, out *bufio.Writer) error {
	// keep distance matrix of roygbv transitions
	dist := make(map[byte]map[byte]int)
	PATTERN := "roygbv"
	for i := 0; i < len(PATTERN); i++ {
		dist[PATTERN[i]] = make(map[byte]int)
	}

	for i := 0; i < len(PATTERN); i++ {
		for j := 0; j < len(PATTERN); j++ {
			val := j - i
			if val <= 0 {
				val += 6
			}
			dist[PATTERN[i]][PATTERN[j]] = val
		}
	}
	// for i := 0; i < len(PATTERN); i++ {
	// 	for j := 0; j < len(PATTERN); j++ {
	// 		fmt.Fprintln(out, PATTERN[i], " - ", PATTERN[j], " = ", dist[PATTERN[i]][PATTERN[j]])
	// 	}
	// }

	var robot string
	fmt.Fscanln(in, &robot)
	cur := PATTERN[0]
	total := 0
	for i := 0; i < len(robot); i++ {
		total += dist[cur][robot[i]]
		cur = robot[i]
		// fmt.Fprintln(out, total)
	}

	fmt.Fprintln(out, total)

	return nil
}

func part2(in *bufio.Reader, out *bufio.Writer) error {
	// roygbv -> rvbgyo

	order := "rvbgyo"
	freq := make(map[byte]int)

	var robot string
	fmt.Fscanln(in, &robot)
	for i := 0; i < len(robot); i++ {
		freq[robot[i]]++
	}

	total := 0
	todeduct := 0
	for i := 0; i < len(order); i++ {
		if freq[order[i]] == 0 {
			todeduct++
			continue

		}
		total += freq[order[i]]*6 - todeduct
		todeduct = 1
	}
	fmt.Fprintln(out, total)
	return nil
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	// part1(in, out)
	part2(in, out)
}
