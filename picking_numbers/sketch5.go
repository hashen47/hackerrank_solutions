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

func getMaxSubArray(a *[]int32, memo *map[int32][]int32, minVal, maxVal, index int32) ([]int32, bool) {
    if index >= int32(len(*a)) {
        arr := make([]int32, 0)
        return arr, true
    }

    if val, ok := (*memo)[index]; ok {
        return val, true
    }

    if maxVal < (*a)[index] {
        maxVal = (*a)[index]
    } else if minVal > (*a)[index] {
        minVal = (*a)[index]
    }

    if maxVal - minVal > 1 {
        arr := make([]int32, 0)
        return arr, false 
    }

    maxLen := 0
    maxArr := make([]int32, 0) 
    for i := index+1; i < int32(len(*a)); i++ {
        arr := make([]int32, 0)

        if (*a)[index] >= (*a)[i] {
            if (*a)[index] - (*a)[i] <= 1 {
                ar, ok := getMaxSubArray(a, memo, minVal, maxVal, i) 
                if ok {
                    arr = append(arr, (*a)[i])
                    arr = append(arr, ar...) 
                }
            }
        } else if (*a)[i] - (*a)[index] <= 1 {
            ar, ok := getMaxSubArray(a, memo, minVal, maxVal, i) 
            if ok {
                arr = append(arr, (*a)[i])
                arr = append(arr, ar...) 
            }
        }

        if len(arr) > maxLen {
            maxLen = len(arr)
            maxArr = append([]int32{}, arr...) 
        }
    }

    /*
    if maxLen == 0 {
        fmt.Printf("index: %d, val: %d\n", index, (*a)[index])
    }
    */
    (*memo)[index] = maxArr
    return maxArr, true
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

    maxArr := make([]int32, 0)
    maxLen := 0
    for i := int32(0); i < length; i++ {
        memo := make(map[int32][]int32, 0)
        arr, _ := getMaxSubArray(&numbers, &memo, numbers[i], numbers[i], i)
        if len(arr) > 0 {
            fmt.Printf("start number: %2d, length: %2d, arr: %v\n", numbers[i], len(arr), arr)
        }
        /*
        */
        if len(arr) > maxLen {
            maxLen = len(arr)
            maxArr = append([]int32{}, numbers[i])
            maxArr = append(maxArr, arr...)
            // maxArr = arr[0:]
        }
    }

    fmt.Printf("%2d : %d\n", len(maxArr), maxArr)
}
