package main

import (
    "fmt"
    "os"
    "bufio"
    "strings"
    "strconv"
)

func handleErr(err error) {
    if err != nil {
        fmt.Fprintf(os.Stderr, "Err: %s", err.Error())
        os.Exit(1)
    }
}

func create2DArray(n int) [][]int {
    arr2D := make([][]int, 0)
    for i := 0; i < n; i++ {
        row   := make([]int, n)
        arr2D = append(arr2D, row)
    }
    return arr2D 
}

func print2DArray(grid *[][]int) {
    for i := 0; i < len(*grid); i++ {
        for j := 0; j < len((*grid)[i]); j++ {
            fmt.Printf("%d ", (*grid)[i][j])
        }
        fmt.Println("")
    }
}

/**
numbers can be also negative 

a b c
  d
e f g
*/
func findHourGlasses(grid *[][]int) {
    maxSum := 0

    for rowI := 0; rowI < 4; rowI++ {
        for colI := 0; colI < 4; colI++ {
            a := (*grid)[rowI][colI]
            b := (*grid)[rowI][colI+1]
            c := (*grid)[rowI][colI+2]
            d := (*grid)[rowI+1][colI+1]
            e := (*grid)[rowI+2][colI]
            f := (*grid)[rowI+2][colI+1]
            g := (*grid)[rowI+2][colI+2]

            sum := a+b+c+d+e+f+g 

            if rowI == 0 && colI == 0 {
                maxSum = sum
                continue
            }

            if sum > maxSum {
                maxSum = sum
            }
        }
    }

    fmt.Printf("Hour Glass Max Sum: %d\n", maxSum)
}

/*
func findHourGlasses(grid *[][]int) {
    m := make(map[string]bool, 0)

    count := 0
    for rowI := 0; rowI < 4; rowI++ {
        for colI := 0; colI < 4; colI++ {
            a := (*grid)[rowI][colI]
            b := (*grid)[rowI][colI+1]
            c := (*grid)[rowI][colI+2]
            d := (*grid)[rowI+1][colI+1]
            e := (*grid)[rowI+2][colI]
            f := (*grid)[rowI+2][colI+1]
            g := (*grid)[rowI+2][colI+2]

            key := fmt.Sprintf("%d%d%d%d%d%d%d", a, b, c, d, e, f, g) 
            if _, ok := m[key]; !ok {
                m[key] = true
                count++
            }
        }
    }

    fmt.Printf("Hour Glass Count: %d\n", count)
}
*/

func main() {
    scanner := bufio.NewScanner(os.Stdin)
    handleErr(scanner.Err())

    grid := create2DArray(6)

    colI := 0
    rowI := 0
    for scanner.Scan() {
        handleErr(scanner.Err())
        for _, ch := range strings.Split(scanner.Text(), " ") {
            n, err := strconv.Atoi(ch)
            handleErr(err)
            grid[rowI][colI] = n
            colI++
        }
        colI = 0
        rowI++
    }

    print2DArray(&grid)
    findHourGlasses(&grid)
}
