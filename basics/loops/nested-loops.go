
package main

import "fmt"

func main() {
    for i := 1; i <= 3; i++ {
        fmt.Println("Outer loop:", i)

        for j := 1; j <= 2; j++ {
            fmt.Println("  Inner loop:", j)
        }
    }
}

