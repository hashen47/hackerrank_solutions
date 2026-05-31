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

func getMaxSubArray(a *[]int32, memo *map[int32]int32, index int32) int32 {
    if index >= int32(len(*a)) {
        return int32(0)
    }

    if val, ok := (*memo)[index]; ok {
        return val
    }

    maxLength := int32(0)
    for i := index+1; i < int32(len(*a)); i++ {
        length := int32(0)

        if (*a)[index] >= (*a)[i] {
            if (*a)[index] - (*a)[i] <= 1 {
                length++
                length += getMaxSubArray(a, memo, i) 
            }
        } else if (*a)[i] - (*a)[index] <= 1 {
            length++
            length += getMaxSubArray(a, memo, i) 
        }

        if length > maxLength {
            maxLength = length
        }
    }

    /*
    if maxLength == 0 {
        fmt.Printf("index: %d, val: %d\n", index, (*a)[index])
    }
    */
    (*memo)[index] = maxLength
    return maxLength
}

func main() {
    file, err := os.Open("data/testcase1.txt")
    handleErr(err)
    defer file.Close()

    scanner := bufio.NewScanner(file)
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
    // fmt.Println(asciiNumbers) // TODO: remove me later (:

    for i := int32(0); i < length; i++ {
        n, err := strconv.ParseInt(asciiNumbers[i], 10, 32)
        handleErr(err)
        numbers[i] = int32(n)
    }

    memo := make(map[int32]int32, 0)
    for i := int32(0); i < length; i++ {
        if _, ok := memo[i]; !ok {
            getMaxSubArray(&numbers, &memo, i)
        }
    }

    maxLength := int32(0)
    maxIndex  := int32(0)
    for index := int32(0); index < length; index++ {
        l, _ := memo[index]
        fmt.Printf("index: %2d, max length: %2d\n", index, l)
        if maxLength < l {
            maxIndex  = index
            maxLength = l
        }
    }

    fmt.Printf("index: %d, value: %d, max length: %d\n", maxIndex, numbers[maxIndex], maxLength)
}
