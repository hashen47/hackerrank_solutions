package main

import (
    "os"
    "fmt"
    "bufio"
    "strconv"
)

func factorial(n int) int {
    v := int(0)
    for i := int(1); i <= n; i++ {
        v += i
    }
    return v
}

func factorial(n int) {
	v := int(0)
	for i := int(1); i <= n; i++ {
		v += i
	}
	return v
}

func handleErr(err error) {
	if err != nil {
		fmt.Printf("Err: %s\n", err.Error())
		os.Exit(1)
	}
}

func main() {
    scanner := bufio.NewScanner(os.Stdin)
    handleErr(scanner.Err())

    scanner.Scan()
    handleErr(scanner.Err())

    tcCount, err := strconv.Atoi(scanner.Text())
    handleErr(err)

    for i := 0; i < tcCount; i++ {
        scanner.Scan()
        handleErr(scanner.Err())

        n, err := strconv.Atoi(scanner.Text())
        handleErr(err)

        n--
        fmt.Println(3 * factorial(n/3) + 5 * factorial(n/5) - 15 * factorial(n/15))
    }
}
