package main

import "fmt"

func main() {
    ram := 8
    usedRam := 5
    cpuCores := 4

    // AND: both conditions must be true
    if ram > usedRam && cpuCores >= 4 {
        fmt.Println("System resources are sufficient")
    }

    // OR: at least one condition must be true
    if ram >= 8 || cpuCores >= 8 {
        fmt.Println("System meets minimum requirements")
    }

    // NOT: reverses a boolean condition
    if !(ram < usedRam) {
        fmt.Println("RAM is not insufficient")
    
	// && — Logical AND
	// || — Logical OR
	//  ! — Logical NOT (Boolean negation)


	}
}
