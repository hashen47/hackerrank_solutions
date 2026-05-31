package main

import (
	"log"
	"strings"
)

type Testcase struct {
	h int32
	m int32
	expect string
}

func main() {
	testcases := []Testcase{
		{
			h: 5,
			m: 47,
			expect: "thirteen minutes to six",
		},
		{
			h: 3,
			m: 0,
			expect: "three o' clock",
		},
		{
			h: 7,
			m: 15,
			expect: "quarter past seven",
		},
	}

	for i, tc := range testcases {
		output := timeInWords(tc.h, tc.m)
		if strings.Compare(output, tc.expect) != 0 {
			log.Fatalf("(%d) h: %d, m: %d, expect: %s, found: %s\n", i, tc.h, tc.m, tc.expect, output)
		}
	}
	log.Println("ALL TESTCASES ARE PASSED ...")
}

func timeInWords(h int32, m int32) string {
	strBuilder := strings.Builder{}

	switch {
		case m == 1 || m == 59:
			strBuilder.WriteString("one ")
		case m == 2 || m == 58:
			strBuilder.WriteString("two ")
		case m == 3 || m == 57:
			strBuilder.WriteString("three ")
		case m == 4 || m == 56:
			strBuilder.WriteString("four ")
		case m == 5 || m == 55:
			strBuilder.WriteString("five ")
		case m == 6 || m == 54:
			strBuilder.WriteString("six ")
		case m == 7 || m == 53:
			strBuilder.WriteString("seven ")
		case m == 8 || m == 52:
			strBuilder.WriteString("eight ")
		case m == 9 || m == 51:
			strBuilder.WriteString("nine ")
		case m == 10 || m == 50:
			strBuilder.WriteString("ten ")
		case m == 11 || m == 49:
			strBuilder.WriteString("eleven ")
		case m == 12 || m == 48:
			strBuilder.WriteString("twelve ")
		case m == 13 || m == 47:
			strBuilder.WriteString("thirteen ")
		case m == 14 || m == 46:
			strBuilder.WriteString("fourteen ")
		case m == 16 || m == 44:
			strBuilder.WriteString("sixteen ")
		case m == 17 || m == 43:
			strBuilder.WriteString("seventeen ")
		case m == 18 || m == 42:
			strBuilder.WriteString("eighteen ")
		case m == 19 || m == 41:
			strBuilder.WriteString("nineteen ")
		case m == 20 || m == 40:
			strBuilder.WriteString("twenty ")
		case m == 21 || m == 39:
			strBuilder.WriteString("twenty one ")
		case m == 22 || m == 38:
			strBuilder.WriteString("twenty two ")
		case m == 23 || m == 37:
			strBuilder.WriteString("twenty three ")
		case m == 24 || m == 36:
			strBuilder.WriteString("twenty four ")
		case m == 25 || m == 35:
			strBuilder.WriteString("twenty five ")
		case m == 26 || m == 34:
			strBuilder.WriteString("twenty six ")
		case m == 27 || m == 33:
			strBuilder.WriteString("twenty seven ")
		case m == 28 || m == 32:
			strBuilder.WriteString("twenty eight ")
		case m == 29 || m == 31:
			strBuilder.WriteString("twenty nine ")

	}

	switch {
	case m == 1:
		strBuilder.WriteString("minute past ")
	case m > 1 && m < 15:
		strBuilder.WriteString("minutes past ")
	case m == 15:
		strBuilder.WriteString("quarter past ")
	case m > 15 && m < 30:
		strBuilder.WriteString("minutes past ")
	case m == 30:
		strBuilder.WriteString("half past ")
	case m > 30 && m < 45:
		strBuilder.WriteString("minutes to ")
	case m == 45:
		strBuilder.WriteString("quarter to ")
	case m > 45 && m < 60:
		strBuilder.WriteString("minutes to ")
	}

	switch {
	case h == 1 && m <= 30:
		strBuilder.WriteString("one")
	case h == 1 && m > 30:
		strBuilder.WriteString("two")
	case h == 2 && m <= 30:
		strBuilder.WriteString("two")
	case h == 2 && m > 30:
		strBuilder.WriteString("three")
	case h == 3 && m <= 30:
		strBuilder.WriteString("three")
	case h == 3 && m > 30:
		strBuilder.WriteString("four")
	case h == 4 && m <= 30:
		strBuilder.WriteString("four")
	case h == 4 && m > 30:
		strBuilder.WriteString("five")
	case h == 5 && m <= 30:
		strBuilder.WriteString("five")
	case h == 5 && m > 30:
		strBuilder.WriteString("six")
	case h == 6 && m <= 30:
		strBuilder.WriteString("six")
	case h == 6 && m > 30:
		strBuilder.WriteString("seven")
	case h == 7 && m <= 30:
		strBuilder.WriteString("seven")
	case h == 7 && m > 30:
		strBuilder.WriteString("eight")
	case h == 8 && m <= 30:
		strBuilder.WriteString("eight")
	case h == 8 && m > 30:
		strBuilder.WriteString("nine")
	case h == 9 && m <= 30:
		strBuilder.WriteString("nine")
	case h == 9 && m > 30:
		strBuilder.WriteString("ten")
	case h == 10 && m <= 30:
		strBuilder.WriteString("ten")
	case h == 10 && m > 30:
		strBuilder.WriteString("eleven")
	case h == 11 && m <= 30:
		strBuilder.WriteString("eleven")
	case h == 11 && m > 30:
		strBuilder.WriteString("twelve")
	case h == 12 && m <= 30:
		strBuilder.WriteString("twelve")
	case h == 12 && m > 30:
		strBuilder.WriteString("one")
	}

	if m == 0 {
		strBuilder.WriteString(" o' clock")
	}

	return strBuilder.String()
}
