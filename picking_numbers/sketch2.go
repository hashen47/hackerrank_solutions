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

func getMaxSubArray(a *[]int32, memo *map[int32][]int32, index int32) []int32 {
    if index >= int32(len(*a)) {
        arr := make([]int32, 0)
        return arr 
    }

    if arr, ok := (*memo)[index]; ok {
        return arr
    }

    maxArr := make([]int32, 0)
    for i := index+1; i < int32(len(*a)); i++ {
        arr := make([]int32, 0) 

        if (*a)[index] >= (*a)[i] {
            if (*a)[index] - (*a)[i] <= 1 {
                arr = append(arr, i)
                arr = append(arr, getMaxSubArray(a, memo, i)...)
            }
        } else if (*a)[i] - (*a)[index] <= 1 {
            arr = append(arr, i)
            arr = append(arr, getMaxSubArray(a, memo, i)...)
        }

        if len(arr) > len(maxArr) {
            maxArr = arr[0:]
        }
    }

    /*
    if maxLength == 0 {
        fmt.Printf("index: %d, val: %d\n", index, (*a)[index])
    }
    */
    (*memo)[index] = maxArr
    return maxArr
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
    // fmt.Println(asciiNumbers) // TODO: remove me later (:

    for i := int32(0); i < length; i++ {
        n, err := strconv.ParseInt(asciiNumbers[i], 10, 32)
        handleErr(err)
        numbers[i] = int32(n)
    }

    memo := make(map[int32][]int32, 0)
    for i := int32(0); i < length; i++ {
        if _, ok := memo[i]; !ok {
            getMaxSubArray(&numbers, &memo, i)
        }
    }

    maxArr   := make([]int32, 0)
    maxIndex := int32(0)
    for index := int32(0); index < length; index++ {
        arr, _ := memo[index]
        if len(maxArr) < len(arr) {
            maxIndex  = index
            maxArr = arr[0:]
        }
    }

    fmt.Printf("start index: %d, max length: %d\n", maxIndex, len(maxArr))
    fmt.Printf("%d ", numbers[maxIndex])
    for _, i := range maxArr {
        fmt.Printf("%d ", numbers[i])
    }
    fmt.Println("")
    // fmt.Printf("index: %d, start value: %v, arr: %d\n", maxIndex, numbers[maxIndex], maxArr)
}
