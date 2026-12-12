package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

type P struct {
	x, y int
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	mp := make(map[int]int)
	var x int
	for {
		if _, err := fmt.Fscanln(in, &x); err != nil {
			break
		}
		mp[x]++
	}

	freq := []P{}
	for k, v := range mp {
		freq = append(freq, P{k, v})
	}

	sort.Slice(freq, func(i, j int) bool {
		if freq[i].y != freq[j].y {
			// return freq[i].y > freq[j].y Part 1
			return freq[i].y < freq[j].y // Part 2
		}
		return freq[i].x < freq[j].x
	})

	product := 1
	for i := 0; i < 3; i++ {
		product *= freq[i].x
		fmt.Fprintln(out, freq[i].x, " ", freq[i].y)
	}

	fmt.Fprintln(out, product)
}
