package main

import (
	"os"
	"fmt"
)

type Testcase struct {
	s      string
	t      string
	k      int
	expect string
}

func main() {
	testcases := []Testcase{
		{s: "abc"        , t: "def"       , k: 6, expect: "Yes"},
		{s: "hackerhappy", t: "hackerrank", k: 9, expect: "Yes"},
		{s: "aba"        , t: "aba"       , k: 7, expect: "Yes"},
		{s: "ashley"     , t: "ash"       , k: 2, expect: "No"},
	}

	for i, tc := range testcases {
		result := appendAndDelete(tc.s, tc.t, tc.k)
		if tc.expect != result {
			fmt.Printf("TEST FAIL (%d): s: %s, t: %s, expect: %s, result: %s\n", i+1, tc.s, tc.t, tc.expect, result)
			os.Exit(1)
		}
	}

	fmt.Println("ALL TESTCASES ARE PASSED...")
}

func appendAndDelete(s string, t string, k int) string {
	i := 0
	for i < len(s) && i < len(t) {
		if s[i] != t[i] {
			break
		}
		i++
	}

	r := len(s) - i + len(t) - i
	if k < r {
		return "No"
	}
	if k == r {
		return "Yes"
	}
	if (k - r) % 2 == 0 {
		return "Yes"
	}
	if len(s) + len(t) <= k {
		return "Yes"
	}
	return "No"
}
