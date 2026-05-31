package main

import (
    "os"
    "fmt"
    "bufio"
    "strconv"
    "strings"
)

func handleErr(err error) {
    if err != nil {
        fmt.Println(err)
        os.Exit(1)
    }
}

func main() {
    scanner := bufio.NewScanner(os.Stdin)
    handleErr(scanner.Err())

    scanner.Scan()
    handleErr(scanner.Err())

    n, err := strconv.ParseInt(scanner.Text(), 10, 32)
    handleErr(err)

    scanner.Scan()
    handleErr(err)

    length       := int32(n)
    asciiNumbers := strings.Split(scanner.Text(), " ")
    numbers      := make([]int32, length)

    for i := int32(0); i < length; i++ {
        n, err := strconv.ParseInt(asciiNumbers[i], 10, 32)
        handleErr(err)
        numbers[i] = int32(n)
    }

    maxLen := 0
    for i := int32(0); i < length-1; i++ {
        count := 1

        // +1
        for j := i+1; j < length; j++ {
            if numbers[i]+1 == numbers[j] || numbers[i] == numbers[j] {
                count++
            }
        }
        if count > maxLen {
            maxLen = count
        }

        // -1
        count = 1
        for j := i+1; j < length; j++ {
            if numbers[i]-1 == numbers[j] || numbers[i] == numbers[j] {
                count++
            }
        }
        if count > maxLen {
            maxLen = count
        }
    }

    fmt.Println(maxLen)
}
