package main

import (
	"os"
	"bufio"
    "fmt"
	"slices"
)

func main() {
	inputs := loadData("input.txt")
	outputs := loadData("output.txt")

	for i, input := range inputs {
		output := biggerIsGreater(input)
		expect := outputs[i]

		if output != expect {
			fmt.Printf("index: %d\n", i)
			fmt.Printf("input : %s\n", input)
			fmt.Printf("output: %s\n", output)
			fmt.Printf("expect: %s\n", expect)
			break
		}
	}
}

func loadData(filename string) []string {
	inputs := make([]string, 0)

	file, _ := os.Open(filename)
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		text := scanner.Text()
		inputs = append(inputs, text)
	}

	return inputs
}

func biggerIsGreater(w string) string {
	chars := []byte(w)

	/*
	for i := len(w)-1; i > 0; i-- {
		for j := i-1; j >= 0; j-- {
			if w[j] < w[i] {
				ch := chars[j]
				chars[j] = chars[i]
				chars[i] = ch
				slices.Sort(chars[j+1:])
				return string(chars)
			}
		}
	}
	*/

	for i := len(w)-1; i > 0; i-- {
		if w[i-1] < w[i] {
			tempI := i
			ch := w[i]
			for j := len(w)-1; j >= i; j-- {
				if w[j] > w[i-1] {
					if ch > w[j] {
						tempI = j
						ch = w[j]
					}
				}
			}
			ch = chars[i-1]
			chars[i-1] = chars[tempI]
			chars[tempI] = ch
			slices.Sort(chars[i:])
			return string(chars)
		}
	}

	return "no answer"
}
