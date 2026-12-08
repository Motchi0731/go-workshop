package main

import "fmt"

func main() {
    ram := 8

    if ram >= 16 {
        fmt.Println("High memory")
    } else if ram >= 8 {
        fmt.Println("Sufficient memory")
    } else {
        fmt.Println("Low memory")
    }
}
