package main

import "fmt"

func main() {
    message := "Go is fun!"

    for index, char := range message {
        fmt.Printf("Index: %d | Character: %c\n", index, char)
    }
}

