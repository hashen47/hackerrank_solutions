package main

import (
    "fmt"
    "math"
)

func main() {
    texts := []string{
        "if man was meant to stay on the ground god would have given us roots",
        "haveaniceday",
        "chillout",
    }

    for _, text := range texts {
        encrypted_text := encryption(text)
        fmt.Println(encrypted_text)
    }
}

func encryption(s string) string {
    s_arr := make([]byte, 0)
    for i := 0; i < len(s); i++ {
        if s[i] == ' ' {
            continue
        }
        s_arr = append(s_arr, s[i])
    }

    sqrt := math.Sqrt(float64(len(s_arr)))
    rows := int(math.Floor(sqrt))
    cols := int(math.Ceil(sqrt))

    if rows * cols < len(s) {
        rows = cols
    }

    result := make([]byte, 0)
    for col := 0; col < cols; col++ {
        for row := 0; row < rows; row++ {
            index := row * cols + col 
            if index >= len(s_arr) {
                break
            }
            result = append(result, s_arr[index])
        }

        if col != cols-1 {
            result = append(result, ' ')
        }
    }

    return string(result)
}

