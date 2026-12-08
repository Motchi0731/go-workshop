package main

import "fmt"

func main() {
    count := 1

    for {
        fmt.Println("Iteration:", count)

        if count == 5 {
            fmt.Println("Stopping the loop")
            break
        }

        count++
    }
} 
