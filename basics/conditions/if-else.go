package main

import "fmt"

func main() {
    ram := 8
    usedRam := 5

    if ram > usedRam {
        fmt.Println("Enough RAM")
    } else {
        fmt.Println("Insufficient RAM")
    }
}
