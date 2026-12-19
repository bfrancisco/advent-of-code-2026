package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// var COLORS = "roygbv"

func part1(out *bufio.Writer, s string) (int, error) {
	n := len(s)

	for size := 1; size <= n; size++ {
		bucket := make([]string, size)
		good := true
		for i := 0; i < n; i += size {
			for j := 0; j < size; j++ {
				if i+j >= n || string(s[i+j]) == "?" {
					continue
				} else if bucket[j] == "" {
					bucket[j] = string(s[i+j])
					// fmt.Fprintln(out, bucket[j], string(s[i+j]))
				} else if bucket[j] != string(s[i+j]) {
					good = false
					break
				}

			}
			if !good {
				break
			}
		}
		if good {
			// fmt.Fprintln(out, s, size)
			// for _, x := range bucket {
			// 	fmt.Fprint(out, x)
			// }
			// fmt.Fprintln(out)
			return size, nil
		}
	}
	return -1, fmt.Errorf("function ended unexpectedly")
}

func part2(in *bufio.Reader, out *bufio.Writer) (int, error) {
	return 0, nil
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	// the idea is just do it.
	// bruteforce from smallest pattern size to length of input.
	// maintain a "bucket" that holds the pattern. if the bucket/pattern
	// is not fullfilled, go to the next pattern size.

	// First idea is to binary search. but search space is not monotonic lol!
	// I wonder if there's an algo that solves this more efficiently..

	var T int
	fmt.Fscanln(in, &T)

	// ------------------------------------------ PART 1

	// ans := 0
	// for t := range T {
	// 	var s string
	// 	fmt.Fscanln(in, &s)
	// 	val, err := part1(out, s)
	// 	if err != nil {
	// 		fmt.Fprintln(out, "test case", t, ":", s, "\nerror:", err)
	// 		break
	// 	}
	// 	ans += val
	// }
	//
	// fmt.Fprintln(out, "\nTotal:", ans)

	// ------------------------------------------ PART 2
	var sb strings.Builder
	for range T {
		var s string
		fmt.Fscanln(in, &s)
		sb.WriteString(s)
	}

	ans, err := part1(out, sb.String())
	if err != nil {
		panic(err)
	}
	fmt.Fprintln(out, ans)

}
