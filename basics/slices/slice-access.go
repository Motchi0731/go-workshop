package main

import "fmt"

func main() {
    numbers := []int{10, 20, 30, 40, 50}

    fmt.Println("First:", numbers[0])

    numbers[1] = 99

    fmt.Println("Modified:", numbers)
}
