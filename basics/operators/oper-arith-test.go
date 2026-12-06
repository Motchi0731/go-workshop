package main

import "fmt"

func main(){
	ram := 8
    use := 3

	fmt.Println("Available Ram: ", ram-use)
	fmt.Println("Is the ram is greater than the used ram: ",  ram>use)
	fmt.Println("Remaining ram: ", ram/2)
}
